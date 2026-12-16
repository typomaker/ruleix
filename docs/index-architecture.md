# Архитектура индекса Ruleix

Ruleix использует RoaringBitmap/roaring v2.26.0 и Go 1.24 или новее. Compound
range filtering пока не полагается на новый fused API: публичный `AndAny`
по-прежнему выполняет COW writable intersection и не устраняет container
allocations, обнаруженные в bitmap-only прототипе шага 5.

## Назначение и модель данных
Ruleix решает обратную задачу поиска: по одному конкретному значению запроса
нужно найти все сохранённые правила, ограничения которых ему соответствуют.
Схема задаётся типизированным деревом `Rule[C]`, построенным из листовых
операторов (`Include`, `Exclude`, ordered-сравнения, `Between`, `CompareBy`) и
конъюнкции `All`.

Основные сущности:

| Сущность | Ответственность |
| --- | --- |
| `Schema[C, ID]` | Owns the rule tree and one smoothed forecast per sizing counter. |
| `Builder[C, ID]` | Owns one build, including the private rule state, ID lookup and streaming memory checks. |
| `Rule[C]` | Закрытый интерфейс узла: валидация и вставка при сборке, оценка кардинальности и поиск во время запроса. |
| `Index[C, ID]` | Неизменяемое скомпилированное дерево, таблица внешних ID, пул временных bitmap и вынесенные исключения. |
| Private `localContext[C, ID]` | One batch-owned cache context, released automatically on return. |
| `Inspector` | Опциональное наблюдение за выбранным представлением и выборочной runtime-телеметрией. |

Внешний `ID` переводится в плотный внутренний `uint32`. Массив
`Index.values` хранит обратное отображение и тем самым задаёт порядок выдачи:
результаты уникальны и возвращаются в порядке первого появления внешнего ID.
Несколько входных записей с одним внешним ID дополняют одно логическое правило.

[Geographic fallback planning](geo-cover.md) uses bounded cell directories, global IDs and Direct checks. [Independent Exact levels](independent-levels.md) partition mixed radii and share a projection. [Shared geographic search](shared-geo-search.md) chooses interning by estimated bytes and reuses Exact results across mask chunks. [Shared radius postings](geo-postings.md) map cells to physical circles, refine once per point and restore ID order before residual filtering. [Adaptive All intersections](all-intersections.md) reuse equality storage and select between sorted, dense and Roaring operations. Experimental [Exact cell keys](geo-exact.md) use the existing All executor before radius refinement. [WithinRadiusBy](geo-radius.md) uses [adaptive dense and sparse grids](geo-grid.md), direct ID checks and
[adaptive batch groups](geo-radius.md#adaptive-geographic-groups) and [multiword All groups](search-batch.md#multiword-groups). [Build-time group preparation](prepared-groups.md) uses a separate budget and spare circle capacity for immutable posting projections. [Adaptive All order](all-batch-order.md) ranks residual probes per group and preserves immutable column identities.

## Общая схема
```text
Rule-схема + поток (constraint, external ID)
                    |
                    v
          Schema.Build -> NewBuilder -> Add* -> Build
                    |
        +-----------+------------+
        |                        |
        v                        v
 compiled Rule tree       []external ID
 postings over uint32     dense ID -> ID
        |
        +--> extracted Exclude rules
        +--> immutable/interned bitmaps
        |
        v
 Index.Search(conditions, found)
        |
        v
 candidate planning -> bitmap intersection or ID scan -> exclusions
        |
        v
 external IDs in insertion order
```

## Сборка индекса
`Schema.Build` checks for nil input, calls `NewBuilder`, stops iteration on the first `Add` error and calls `Builder.Build`. Invalid policies prevent iteration. Both entry points share these stages:
1. [Full postings](release-0.11.0.md#full-postings) cannot trigger per-ID validation by themselves. [Release sizing](release-0.11.0.md#reservations) stages large equality reservations and promotes the external ID map at 65,536 distinct values. Assign stable node numbers and reserve from successful build statistics. An optional `NewBuilder(WithSizeHint(n))` scales reservations for this build. [Build sizing](build-and-local-lookup.md#build-sizing) covers each rule, compact geographic storage and deferred allocation.
2. Входной поток читается один раз. Каждая запись валидируется, внешний ID
   дедуплицируется и переводится во внутренний `uint32`, после чего ID
   добавляется во все относящиеся к ограничению postings. See [ordered Build and Local planning](build-and-local-lookup.md) for duplicate insertion and interning.
3. `Lossy`-декораторы анализируют собранное состояние и выбирают точное либо
   консервативное приближённое представление в пределах бюджета.
4. Собирается статистика успешной сборки, дерево упрощается: раскрываются
   вложенные `All`, убираются дубликаты и нейтральные узлы. Пустой `All()`
   является логической истиной и компилируется в posting всех плотных ID.
5. `Inspect` отделяется от обычного hot path. Для выборочно наблюдаемых
   `Local` сохраняется observed-вариант дерева, обычные поиски используют
   вариант без runtime-инструментации.
6. Build-only precision-controller state удаляется после переноса `Inspect.Mode` и `Granularity` в immutable snapshot;
   `CompareBy(EQ)` получает готовую exact либо quantized lookup-операцию без runtime-проверки режима.
7. `Exclude` извлекаются из положительного дерева в отдельный список. Это
   позволяет сначала выбрать кандидатов, а затем удалить запрещённые ID, не
   материализуя универсальный положительный posting каждого `Exclude`.
8. Эквивалентные неизменяемые bitmap интернируются. Для `All` компилируются
   физические алиасы и классы повторяющихся equality-результатов, чтобы не
   выполнять одинаковую работу несколько раз.
9. Strict wildcard-complement equality classes are compiled into one component.
   Search keeps a safe copy-on-write seed, intersects the remaining concrete
   postings in cardinality order, and unions the sides; the proof is in
   [`strict-equality-antonyms.md`](strict-equality-antonyms.md).
10. Ordered-структуры и остальные узлы подготавливаются к поиску; Roaring
   bitmap переводятся в copy-on-write режим до публикации индекса.

Geographic compilation consumes contiguous circles. Unknown-size builds flatten full chunks once. Grid and group permutations borrow the link field before ID chains are installed. One-based links use 32 bits with native-width chains above the link limit.

Only a successful Build publishes new hints and inspector snapshots. A failed Build leaves previous indexes and statistics intact. Large temporary ID tables store ordinals and check the actual external keys in the output vector. A bounded probe falls back to a normal map.

Large equality rebuilds can recycle duplicate arrays in disjoint windows after exact comparison. Non-nil data with zero capacity marks both owners read-only during insertion. A new ID detaches the list or promotes it to a bitmap. Without streaming memory accounting, previously empty fields can accumulate a contiguous wildcard prefix until input ends or diverges. All scratch belongs to one Build. See the [rebuild decisions](optimization-decisions.md#rebuild-allocation-optimization-accepted).

## Физические представления
Все postings содержат плотные внутренние ID. Основной формат для средних и
крупных множеств — `roaring.Bitmap`, но equality-индекс экономит память на
малых множествах.

### Equality (`Include`)

A missing query matches the wildcard alone. A present key adds its posting.
Up to three keys use inline slots. Cold insertion of the second key reserves
space for all three postings. The fourth promotes lookup to a map of
keys to uint32 offsets. A singleton stores its ID directly. A short list
stores 2–32 sorted distinct IDs through a GC-visible typed pointer and byte
length and capacity. Only Build uses spare capacity. Larger lists use Roaring.
The descriptor occupies 32 bytes on 64-bit targets. During final interning,
four exact matches in a 128-key prefix admit a 4,096-slot scratch table.
Only equal short lists share storage. Collisions evict candidates, preserving
independent descriptors, ordinals and logical counts. The table dies before
publication. Query lookup and external IDs need no global interning.

### Exclusion (`Exclude`)

Хранится equality-индекс запрещённых значений. Отсутствующее сохранённое
значение ничего не запрещает. При запросе posting совпавшего запрета удаляется
из кандидатов либо проверяется напрямую для малого числа ID.

### Ordered-сравнения

`Greater`, `GreaterOrEqual`, `Less` и `LessOrEqual` используют
`orderedIndex`: отсортированные значения сгруппированы в блоки по 64 элемента,
у каждого значения и блока есть posting. Полные блоки объединяются агрегатами,
а граничный блок просматривается по значениям. Для поддерживаемых скалярных
типов и `time.Time` дополнительно строится таблица маршрутизации к логическому
блоку. Prefix sums кардинальностей дают дешёвую оценку диапазона.
Eligible 1–8-slot ordered and single-operator CompareBy leaves use [direct native consumers](native-ordered-search.md), subject to shared-owner memory and ordered-layout gates; other leaves and Between retain their established layouts. The earlier [bitmap adapter](ordered-small-postings.md) remains rejected.

### `Between`

Один логический узел содержит два ordered-индекса: нижняя граница проверяет
`stored.from <= query.from`, верхняя — `query.until <= stored.until`. Итогом
является пересечение результатов обеих сторон. Каждая отсутствующая
сохранённая граница является wildcard только для своей стороны.
See [compact Between bounds](between-compact-bounds.md) for the optional layout.

### `CompareBy`

Узел содержит wildcard posting и до пяти ordered-индексов — по одному для
`EQ`, `LT`, `LTE`, `GT`, `GTE`. Оператор берётся из сохранённого ограничения;
оператор в запросе игнорируется. Подходящие диапазоны выбранных индексов
объединяются с wildcard.

### `All`

`All` selects its physical algorithm per query. Its planning invariants,
compiled child operations, and execution choices are documented in
[`query-execution.md`](query-execution.md).

## Выполнение запроса
Обычный листовой запрос получает временный bitmap из `bitmapPool`, заполняет
его через `root.search`, вычитает объединённые исключения и переводит
внутренние ID во внешние через `Index.values`.

Для корневого `All` используется специализированный путь:

1. Дети ранжируются по кэшированной, дешёвой или расчётной оценке
   кардинальности и стоимости выполнения. Нулевой результат завершает поиск.
2. Совпадающие физические equality-результаты дедуплицируются.
3. Узкий начальный набор может проверяться по ID без материализации всех
   дочерних bitmap. Более широкий набор материализуется и пересекается в
   выбранном порядке.
4. На ранних пересечениях возможна остановка по пустому результату или по
   непересекающимся диапазонам bitmap.
5. Исключения применяются напрямую к малому набору кандидатов либо общим
   bitmap после положительной части запроса.
6. Финальные внутренние ID перечисляются по возрастанию, что совпадает с
   порядком первого появления внешних ID.

`Search` appends matching values to the caller-provided slice.

API maintenance verification (2026-09-09): the unused callback-based
iteration methods and their dedicated materialization path were removed.
`go test ./...` passed; the change only deletes executable production lines,
so there are no added or modified executable lines requiring diff coverage.

## Temporary memory and batch contexts

`Index.Search(conditions, found) bool` is the sole public search entry point. Its return value reports whether this call appended any match, excluding preexisting results; flags propagate through all chunks without early termination. It
validates equal outer lengths, then owns one private `localContext` for the
whole request. The former single-condition kernel remains private for short
batches and fallback. See [API migration](batch-api-migration.md).

Every cacheable filter miss is admitted immediately. Cached query results are
cleared when Search returns; reusable per-node storage and learned child orders
return to the owning Index's pool. Retained storage can scale with cardinality,
schema size and simultaneous calls. Published postings remain immutable.
The old shared scratch pool remains an internal kernel control, not a public
alternative with a different retention policy.

Every admitted `All` result keeps compact internal IDs, including wide results,
so an exact query-key hit can append output without ranking, bitmap copying, or
Roaring iteration. Local scratch bitmaps are also reusable regardless of size.
The result is addressed by a collision-safe tuple of original query-side values;
physical keys are intentionally not cache keys because rehashing them costs more
than comparing their semantic values. Ordinary and grouped query-key validation
use separate lookup loops. [Empty-plan guards](local-zero-plan.md) skip impossible plan lookups. [Early empty checks](local-early-empty.md) prepare cheap traversal and key-absence probes, then recheck a rejecting root operand through the cold result path using existing Local scratch. Once an `All` result plan exists, ordinary validation
reads the immutable prepared execution slots directly instead of rechecking their
availability for every child of every cache slot. See [Local candidate masks](local-candidate-structural-trials.md#implementation), [narrow execution](local-interval-and-narrow-trials.md), and [Include projection](local-predicate-projection-trials.md#selected-projection) for small exact candidate sets. [Portable prepared ranges](local-between-go.md) reuse existing scratch for prepared sets of 9–16 IDs. [Batch search](search-batch.md) reuses these Build descriptors, groups related offers by exact posting identity and applies shared candidate masks; unsupported shapes use the private single-condition kernel. [Further planning](batch-planner.md) evaluates five ideas and adds a bounded short-batch source stored in existing descriptor padding.

The private context release clears query identity and result state,
returns reusable storage to the owning Index, and publishes sampled telemetry.
The public API never exposes the context or requires an explicit Close.

## Lossy-представления
### Целевой контракт ключей общей exact/lossy-архитектуры
Этот контракт описывает действующие общие posting-структуры. Equality больше
не имеет `quantizedEqualityRule`: Exact и Lossy публикуют один generic
`eqRule[T,V,K]` с общей логикой. На level 0 `K=V` и ключом служит исходное
comparable-значение; после первого downgrade `K=uint64`, а каждый следующий
уровень очищает дополнительные младшие биты. Оставшиеся ordered `quantized*Rule`
пока являются только build/streaming wrappers и не задают отдельный search
engine.

`eqRule` не определяет диагностический Exact/Lossy режим из physical key type
или уровня quantizer-а. Режим фиксирует build-политика: streaming-контроллер
помечает лист Lossy только после выполненного downgrade, а при публикации эта
метаинформация переносится в `inspectionDetailsRule`. Поэтому runtime equality
rule отвечает только за единый physical/search path.

Exact `Include` не компилирует lossy codec и принимает любой `comparable` тип,
который может хранить `equalityIndex[V]`. Codec компилируется лениво только при
подготовке первого lossy-поколения; неподдерживаемый semantic type поэтому
отклоняет `Lossy(...).Build`, но не ограничивает Exact API.

Для equality level 0 использует `V` напрямую и не вызывает semantic codec.
Первый переход хеширует каждый distinct `V` и создаёт новое поколение с
`uint64`; уровни 1–17 последовательно очищают младшие биты. Поэтому после
первого rebuild следующий ключ получается только из текущего числа. Для ordered
скаляров exact key сохраняет порядок `Compare`; для произвольного `V` ту же
роль играет значение вместе с build-скомпилированным comparator-ом.

`quantized key` — идентификатор класса exact keys плюс представимый диапазон
этого класса. Identity-quantizer возвращает одноэлементный класс исходного
exact key. Внутренний контрольный build-режим уже проводит поддерживаемые
Lossy-правила через policy analyzer и выбирает exact-key вершину их
representation ladder; это не публичный способ обойти `MemoryLimit`.
Lossy-quantizer может только объединять классы. Posting нового
класса равен объединению postings всех входящих классов; разделять posting или
восстанавливать отброшенное исходное значение запрещено.

Precision ladder задаётся конечной цепочкой `P0 > P1 > ... > Pn`, где `P0` —
identity, а каждый следующий уровень является разбиением не тоньше
предыдущего. Для каждого уровня существует детерминированная build-only функция
`coarsen_i(key_i) -> key_{i+1}`. Она использует только текущий quantized key и
его представимый диапазон. Поэтому повторный streaming downgrade не требует
exact values и не зависит от порядка поступления записей. Уровни, которые не
освобождают accounted bytes после фактического слияния postings, могут быть
пропущены планировщиком, но порядок оставшихся уровней не меняется.

Общий build-only `rebuildPostingGeneration` создаёт независимое поколение из
текущих `(quantized key, posting)`: применяет переданный `coarsen`, объединяет
bitmap-ы совпавших ключей и считает новое поколение с проверкой переполнения.
Старые bitmap-ы не изменяются, поэтому владелец либо атомарно принимает
полностью собранную пару `(generation, accounting)` и освобождает прежнюю map,
либо при ошибке продолжает использовать прежнее поколение. Primitive является
общей build-only границей equality и ordered layout-ов. Последующие шаги
перевели equality rebuild и ordered comparator coarsening на эти primitives.

Для equality диапазоном класса служит вложенный интервал полного hash-space.

Equality использует `equalityIndex[V]` на level 0 и `equalityIndex[uint64]` на
уровнях 1–17. Это две специализации одного `eqRule[T,V,K]` и одной реализации
insert/search/cardinality/matching. Первый streaming-переход хеширует exact
ключи и очищает младшие 48 бит, оставляя 16 старших; каждый следующий уровень
очищает ещё один retained bit. После перехода индекс не удерживает исходное
`V`, а rebuild вычисляет следующий ключ только из текущего integer key.
Публикация заменяет поколение целиком; поздние insert и query проходят через
hash-and-round transformer. Сортировка полных hash перед сборкой делает форму одинаковой для
ordered и shuffled input. Дубликаты ID объединяются общим `equalitySet`, а
wildcard остаётся общей posting-семантикой Exact и Lossy.
Лестница имеет уровни 0–17: исходное `V`, 16 старших бит hash и последовательное
удаление одного младшего retained bit до универсального нулевого ключа. Каждый
текущий ключ однозначно преобразуется в следующий без повторного hash или
исходного значения. Для
ordered-ключей класс хранит замкнутую оболочку представимых exact keys.
Огрубление объединяет соседние оболочки. Это позволяет безопасно повторять
преобразование после удаления исходных значений. Numeric и comparator-backed
ordered classes используют один и тот же envelope/rebuild контракт.

Нулевое значение с `ok == true` всегда кодируется как конкретный ключ;
`ok == false` остаётся отдельным wildcard posting и не проходит quantizer.
Компиляция encoder/quantizer выполняется в `Build`; опубликованный search path
не должен применять reflection или выбирать уровень precision динамически.
Equality уже следует этой форме: identity encoder возвращает `V` на level 0,
а hash encoder и `equalityQuantizer` используются после первого downgrade.
Policy interface в insert, search и последующее coarsening не попадает.

Standalone `Greater*`/`Less*` Exact и Lossy публикуют один `orderedRule` с одним
`orderedIndex`. В rule нет level, quantizer или key transformer: insert и query
передают исходный `V` в общие search, cardinality, `matchesID`, range walk,
candidate filtering и Local cache. Lossy-controller отличается единственной
build-операцией: он создаёт новое поколение, объединяя одну соседнюю пару с
минимальной union-cardinality, после чего глобальный selector повторяет выбор.
Для `Greater*` posting пары хранится под нижним ключом, для `Less*` — под
верхним, поэтому обычный Exact matcher консервативно читает его без query-time
округления. Numeric, time и arbitrary comparator используют один алгоритм.

Build-only `orderedRuleBuildState` отмечает квантованное поколение для корректной вставки оставшегося streaming input и
удаляется до подготовки опубликованного дерева. Поздний внешний ключ остаётся новым крайним, внутренний присоединяется к
ближайшей наружной границе. Standalone ordered rule повторно использует очищенный build-only backing array прежнего
поколения; `finalizeBuild` удаляет его до публикации, а следующий pressure rebuild заново выбирает соседнюю пару.
Флаг поколения не является режимом правила: `orderedRule`, `compareByRule` и
`betweenRule` не реализуют `inspectionMode` и не выводят Exact/Lossy из своего
build-state. Первый lossy-переход, последующие rebuild и diagnostic
mode/granularity выбирает только внешний Build-policy wrapper
`streamingAdaptiveLeaf`; опубликованное дерево сохраняет зафиксированную им
inspection metadata.
Последний `prepareSearch` строит обычные block aggregates, prefix sums и
routing, поэтому finest lossy больше не выполняет линейный union legacy
physical keys. `Between` и `CompareBy` теперь используют те же `orderedRule` и
`orderedIndex`. Streaming rebuild общих `betweenRule` и `compareByRule`
выбирает одну сторону/оператор и объединяет соседей соответствующего индекса;
отдельных lossy runtime/search types нет. Для `CompareBy(EQ)` build выбирает функцию без захвата: exact lookup ищет равный
physical key, quantized lookup — первый верхний key не ниже query. Опубликованный rule вызывает выбранную операцию и не
хранит признак exact/lossy.
Legacy специализированное lossy ordered-представление, `lossyBetweenRule` и `lossyCompareByRule`
удалены. Повторное огрубление независимо клонирует текущее поколение postings,
объединяет соседнюю пару и не требует исходных exact values.

`Inspect.Strategy` называет общее физическое семейство (`equality`, `ordered`, `between`, `compare-by`), а не lossy-вариант layout. Exact/lossy различаются
через policy metadata в `Inspect.Mode`; `Granularity` сообщает число текущих physical keys. Equality posting rebuild сортирует `uint64` keys перед merge и
публикацией, поэтому aggregate pressure не зависит от randomized Go map
iteration.

Build lifecycle разделяет mutable и immutable состояния. Streaming pressure и все downgrade выполняются до `optimizeRule`, bitmap interning и
`prepareRuleSearch`. После захвата inspection metadata отдельный финализатор
обнуляет build-only state во всех опубликованных ordered/Between/CompareBy
узлах. Сам `orderedIndex` не содержит mode/quantized flag. Только финальный `prepareSearch` строит `orderedIndex`
routing, block prefixes и, где требуется оператором, range blocks; входной
iterator для этого не перечитывается. После публикации Index эти структуры
больше не перестраиваются, а build-only adaptive wrappers уже удалены.

Для ordered-оператора обозначим оболочку класса как `[lo, hi]`, а хранимую
границу как `s`. Преобразование границы определяется записью сравнения со
стороны query и всегда ослабляет предикат:

| Правило или оператор `CompareBy` | Exact-предикат | Преобразованная граница |
| --- | --- | --- |
| `Greater`, `GT` | `query > s` | `lo` |
| `GreaterOrEqual`, `GTE` | `query >= s` | `lo` |
| `Less`, `LT` | `query < s` | `hi` |
| `LessOrEqual`, `LTE` | `query <= s` | `hi` |
| `EQ` | `query == s` | весь класс `[lo, hi]` |

Strict-оператор остаётся strict после преобразования. Например, `query > lo`
может принять лишнее значение внутри класса, но не потеряет ни одного
совпадения `query > s`. Inclusive-оператор аналогично сохраняет inclusive.
`CompareBy(EQ)` выбирает posting всего класса, если query попал в его оболочку;
это эквивалентно расширению равенства в обе стороны, а не выбору одного края.

`Between` задаёт `stored.from <= query.from && query.until <= stored.until`.
Поэтому `stored.from` преобразуется в `lo`, а `stored.until` — в `hi`.
Отсутствующая query-граница по-прежнему совпадает только с wildcard той же
стороны: quantizer не превращает missing в конкретный диапазон.

Для каждого преобразованного предиката `Q` и каждого `s` в классе обязательна
импликация `exact(s, Q) => quantized([lo, hi], Q)`. При слиянии соседних
классов новая оболочка равна `[min(lo_i), max(hi_i)]`, поэтому та же импликация
сохраняется при любом числе streaming downgrade. Обратная импликация не
требуется: дополнительные кандидаты являются допустимыми false positives.

Контракт повторно проверен 2026-09-01 на чистом `97c9e00`: differential-
матрица всех поддерживаемых публичных правил, включая strict/inclusive
границы, missing values, повторяющиеся ID и все операторы `CompareBy`, доказала
полное равенство identity-lossy и Exact и включение результатов Exact в
обычный Lossy после streaming downgrade. Команды проверки и сопоставимый
baseline приведены в [`performance-history.md`](performance-history.md).

Equality unification step 9 завершил этот переход: единственный `eqRule`
выполняет insert, search, cardinality, `matchesID`, planning lookup, Local cache,
bitmap preparation/interning и equality-class assignment на всех уровнях.
Его specialization `equalityIndex[V]` получает comparable value на level 0, а
после pressure атомарно заменяется `equalityIndex[uint64]`. Коллизии transformed keys
объединяются `equalityIndex.addSet`, а streaming pressure публикует независимое
поколение через общий checked `rebuildPostingGeneration`. Смена generic
specialization не меняет generic search-логику и не вводит отдельный lossy
equality runtime/search wrapper.

Функциональный gate шага 9 проверен 2026-09-03 командами `go test ./...`,
`go test -race ./...` и `go test -count=1 -coverprofile=... ./...`; все suites
прошли, repository coverage составил 90.8%, а coverage изменённых executable
production statements — 96.8% (91/94). Benchmarks и profiles на этом шаге не
запускались.

`Lossy(rule, MemoryLimit(n))` компилируется во время `Build`. Если точное
представление укладывается в детерминированно учитываемый бюджет, оно
сохраняется. Иначе планировщик выбирает поддерживаемое приближённое
представление. Его контракт:

```text
lossy result ⊇ exact result
```

То есть допустимы ложноположительные результаты, но не ложноотрицательные.
Один `Lossy` вокруг `All` распределяет общий бюджет между поддерживаемыми
листьями. Вложенные `Lossy` образуют дерево жёстких ограничений: сначала
каждое поддерево доводится до собственного локального лимита, затем предок
может выбрать дополнительные дискретные downgrade-шаги в этом поддереве, но
не может вернуть ему память сверх локального cap. Поэтому фактический лимит
поддерева равен минимуму локального ограничения и доступного бюджета предка.
Обычные вложенные `All` разделяют пул ближайшей политики, а граница `Lossy`
сохраняет собственные accounting и `Inspect`. Детали стратегий и формулы memory accounting описаны в
[lossy-index.md](lossy-index.md).

Aggregate-планирование начинает со всех exact-листьев и на каждом шаге
сравнивает только следующую доступную ступень каждого листа. Выбирается ступень,
освобождающая больше всего accounted bytes; равенства разрешаются большим
текущим размером листа и затем порядком схемы. Поэтому крупный UUID-лист может
последовательно пройти несколько finer physical key-ступеней, пока остальные листья
остаются exact; планировщик останавливается сразу после достижения лимита.

Снапшот политики публикует через `MemoryLimit` фактически доступный лимит после
локального ограничения и ограничений предков. Он и accounted usage принадлежат
одной неизменяемой build-generation; выбранный exact/lossy mode и granularity
публикуются вместе с ними.

Однопроходный `Build` вычисляет приватную мягкую цель как saturating
`MemoryLimit + MemoryLimit/4`. Проверка продолжается на каждом checkpoint и
после первой компиляции. При превышении цели общий селектор точно строит либо
рассчитывает retained usage полного следующего поколения каждого доступного
exact- и lossy-листа, выбирает максимальное освобождение, затем больший текущий
usage и schema order, и выполняет по одному шагу до возврата под soft target.
Вложенные policy сначала применяют собственный cap, поэтому освобождённые ими
байты входят в последующее решение предка. Exact-лист хранит build-only
adaptive holder лишь до первого выбранного downgrade; перед публикацией holder
удаляется, поэтому search path не получает дополнительный узел. Последующие
equality, ordered, `Between` и `CompareBy`
значения вставляются непосредственно в скомпилированные physical keys; universal
tail и дополнительная search-обёртка не используются. Exact-листья, которые
aggregate planner решил сохранить, продолжают собираться как exact до тех пор,
пока следующий checkpoint не выберет их по максимальному выигрышу. Выход
numeric-значения за prefix range
пересчитывает сетку и переносит старые postings во все пересекающиеся новые
интервалы. Comparator-сетки добавляют крайний boundary и объединяют соседнюю
пару; при memory pressure equality, numeric и comparator physical keys огрубляются
ступенчато. Эти операции выполняются только в `Build`. Финальный hard gate
отдельно продолжает те же полные переходы и разрешает terminal generation лишь
когда более точные уровни не помещаются; если сумма terminal usage выше лимита,
`Build` завершается ошибкой. Мягкая цель и
`MemoryLimit` описывают Ruleix accounting, а не Go heap, metadata или RSS.

Структура `Lossy`-политик валидируется один раз перед чтением записей. Ошибки
некорректной вложенной политики и ошибки планирования используют один
детерминированный schema path (`Lossy/child/All[i]/...`), поэтому диагностика
не зависит от размеров выбранных представлений и не добавляет обход дерева на
каждую входную запись.

Equality level 0 использует исходные comparable-ключи. Для Lossy во время
`Build` один рефлексивный разбор статического типа компилирует
полный hash для именованных скаляров, fixed-byte массивов/UUID, рекурсивных
массивов и структур. Структуры читаются только по смещениям семантических полей,
без padding; pointer и channel следуют Go identity, включая поле location у
`time.Time`. String codec использует стабильный tagged FNV без process-local
seed; map-backed build inputs сортируются до создания физического порядка.
Готовый leaf хранит типизированную функцию codec и один текущий уровень.
Level 0 не вызывает codec; level 1 сохраняет старшие 16 бит полного hash, а
каждый следующий уровень очищает ещё один младший retained bit до нуля. В
search path нет reflection. Интерфейсы остаются типизированной
ошибкой `Build`: их динамический тип нельзя безопасно кодировать без runtime
диспетчеризации. Ordered-правила используют общий `orderedIndex` для чисел и
произвольного `V`. `Between` хранит две outward-rounded ordered стороны;
`CompareBy` — до пяти ordered-индексов операторов. Exact и lossy используют
одни matcher-ы и Local caches. В search path нет reflection; структурный обход
применяется только при build-time accounting.

## Параллелизм и жизненный цикл
- `Index` неизменяем после `Build`; `Search` конкурентен.
- Each Search call owns an independent private context and caller-owned outputs.
- Builders may interleave. Serialize shared schema access, including finalization. Every successful completion updates the current forecasts in completion order. Published indexes remain independent.
- A builder consumes each entry immediately. Setup, insertion and finalization failures persist. Success closes the builder. Discarding an unfinished builder publishes nothing.
- Максимальное число уникальных внешних ID ограничено пространством `uint32`.

## Карта исходного кода
| Файл | Содержимое |
| --- | --- |
| `rule.go` | Закрытый интерфейс правил, общие capabilities и оптимизация дерева. |
| `incremental.go`, `builder.go`, `native_root_dispatch.go`, `native_query_captured.go` | Immutable native dispatch facts in existing mode padding; optional single-fragment capture and context-owned bounded IDs avoid repeated key/cardinality work; [contracts and paired evidence](dispatch-candidates.md#4-native-miss-preparation) retain the ranked/query-only and broad-cache alternatives. |
| `index_search.go`, `search_materialization.go`, `search_batch.go`, `batch_context.go` | Search, batch dispatch and request context setup. Native-batch and single-query modes share the original execution byte and reset at close; the [production harness](production-public-benchmark.md) checks complete calls against a scan oracle, and the [route comparison](batch-route-verification.md) isolates default Typed from ordinary fallback. |
| `eq.go`, `equality_build_buffers.go`, `immutable_cardinality.go`, `not.go` | Equality/exclusion indexes; immutable posting/wildcard counts reuse existing storage with exact fallback. Equality class reservation counts physical sources during final interning and reuses the construction-only hint slot, preserving dense reservations without a second scan or new Index fields; [Build heap evidence](build-heap-experiments.md). Build-only wrappers share a bounded buffer workspace, admitted after 1024 eligible releases, and unwrap before publication; only replaced arrays are reusable. |
| `ordered.go`, `ordered_index.go`, `ordered_boundary_cardinality.go` | Ordered routing and exact boundary counts; native prefixes are reused without a new array. |
| `between.go`, `compare_by.go` | Составные ordered-представления. |
| `all*.go`, `planning_cardinality*.go`, `native_lazy_ranked.go`, `search_batch.go`, `batch_posting_groups.go`, `batch_typed.go`, `batch_tiny_dispatch.go`, `batch_between_tiny.go`, `batch_adaptive_group.go`, `batch_between_union.go`, `batch_adaptive_rows.go`, `batch_between_rows.go`; [redundant-work experiments](production-path-experiments.md) | Conjunction and batch routing; first-group reuse and collision-aware fixed-scratch posting grouping preserve getter/row order without new Index state; [adaptive surviving masks](adaptive-between.md) preserve source slots and select reached range kernels; [Between work reduction](between-optimizations.md) and [ordered candidate capture](all-ordered-capture.md) reuse reached query bounds; [dispatch audit](batch-dispatch-audit.md), [followups](dispatch-candidates.md) and [planning evidence](cardinality-build-counts.md) record other proofs and controls. |
| `bitmap_pool.go`, `bitmap_intern.go`, `local_cache.go` | Scratch pools, reusable node caches and equality interning. The pool checks all five cache interfaces before calling the node reset method. Only all-nil nodes are skipped. Populated caches retain their cleanup and reuse contracts. The [early-miss correction](production-miss-cause.md) records placement controls, avoided interface-array work and production acceptance. |
| `lossy.go`, `lossy_policy.go`, `*_streaming.go` | Pressure selector, policy limits и переходы lossy-поколения. |
| `canonical_value.go`, `ordered_rebuild.go` | Канонизация equality и объединение соседних ordered keys. |
| `inspect.go` | Build snapshots и выборочная runtime-телеметрия. |

## Инварианты корректности

При изменении архитектуры необходимо сохранять следующие свойства:

- wildcard определяется только `ok == false`; ноль с `ok == true` конкретен;
- внешний ID возвращается не более одного раза и в порядке первого появления;
- точный индекс не добавляет и не теряет совпадения;
- lossy-индекс не теряет ни одного точного совпадения;
- опубликованные postings не изменяются во время поиска;
- ошибка сборки не публикует частичный индекс или новый snapshot;
- `Inspect` не меняет результат и обычный search hot path.
