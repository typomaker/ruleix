TEXT github.com/typomaker/ruleix.(*Index[go.shape.struct { github.com/typomaker/ruleix_test.productionDumpOffer; CustomerUUID github.com/google/uuid.UUID "json:\"customer_uuid\""; Activity github.com/typomaker/ruleix_test.productionDumpRange "json:\"activity\""; SlotTime github.com/typomaker/ruleix_test.productionDumpRange "json:\"slot_time\"" },go.shape.[16]uint8]).batchContext(SB) /private/tmp/ruleix-public-production/context-prototype/candidate-src/batch_context.go
  batch_context.go:4    0x100225b80     f9400b90        MOVD 16(R28), R16
  batch_context.go:4    0x100225b84     eb3063ff        CMP R16, RSP
  batch_context.go:4    0x100225b88     54000a69        BLS 83(PC)
  batch_context.go:4    0x100225b8c     f81a0ffe        MOVD.W R30, -96(RSP)
  batch_context.go:4    0x100225b90     f81f83fd        MOVD R29, -8(RSP)
  batch_context.go:4    0x100225b94     d10023fd        SUB $8, RSP, R29
  batch_context.go:5    0x100225b98     3980001b        MOVB (R0), R27
  type.go:195       0x100225b9c     91036001        ADD $216, R0, R1
  type.go:195       0x100225ba0     b000299b        ADRP 5443584(PC), R27
  type.go:195       0x100225ba4     3954bb63        MOVBU 1326(R27), R3
  type.go:195       0x100225ba8     360000a3        TBZ $0, R3, 5(PC)
  type.go:195       0x100225bac     b24003e3        ORR $1, ZR, R3
  type.go:195       0x100225bb0     f8e30024        ?
  type.go:195       0x100225bb4     8b030084        ADD R3, R4, R4
  type.go:195       0x100225bb8     14000006        JMP 6(PC)
  type.go:195       0x100225bbc     b24003e3        ORR $1, ZR, R3
  type.go:195       0x100225bc0     c85ffc24        LDAXR (R1), R4
  type.go:195       0x100225bc4     8b030084        ADD R3, R4, R4
  type.go:195       0x100225bc8     c81bfc24        STLXR R4, (R1), R27
  type.go:195       0x100225bcc     b5ffffbb        CBNZ R27, -3(PC)
  batch_context.go:7    0x100225bd0     f9401001        MOVD 32(R0), R1
  batch_context.go:7    0x100225bd4     b5000061        CBNZ R1, 3(PC)
  batch_context.go:7    0x100225bd8     f9407001        MOVD 224(R0), R1
  batch_context.go:7    0x100225bdc     b4000081        CBZ R1, 4(PC)
  batch_context.go:6    0x100225be0     f240149f        TST $63, R4
  batch_context.go:6    0x100225be4     9a9f17e1        CSET EQ, R1
  batch_context.go:7    0x100225be8     14000002        JMP 2(PC)
  batch_context.go:7    0x100225bec     aa1f03e1        MOVD ZR, R1
  type.go:195       0x100225bf0     f90037e0        MOVD R0, 104(RSP)
  type.go:195       0x100225bf4     f9003fe2        MOVD R2, 120(RSP)
  batch_context.go:7    0x100225bf8     3900dfe1        MOVB R1, 55(RSP)
  batch_context.go:8    0x100225bfc     91022003        ADD $136, R0, R3
  batch_context.go:9    0x100225c00     36000041        TBZ $0, R1, 2(PC)
  batch_context.go:10   0x100225c04     9102c003        ADD $176, R0, R3
  batch_context.go:12   0x100225c08     aa0303e0        MOVD R3, R0
  batch_context.go:12   0x100225c0c     97f99a61        CALL sync.(*Pool).Get(SB)
  batch_context.go:12   0x100225c10     b0002042        ADRP 4231168(PC), R2
  batch_context.go:12   0x100225c14     913d2042        ADD $3912, R2, R2
  batch_context.go:12   0x100225c18     eb02001f        CMP R2, R0
  batch_context.go:12   0x100225c1c     54000040        BEQ 2(PC)
  batch_context.go:12   0x100225c20     aa1f03e1        MOVD ZR, R1
  batch_context.go:13   0x100225c24     b4000061        CBZ R1, 3(PC)
  batch_context.go:20   0x100225c28     aa0103e0        MOVD R1, R0
  batch_context.go:13   0x100225c2c     14000016        JMP 22(PC)
  batch_context.go:14   0x100225c30     3940dfe0        MOVBU 55(RSP), R0
  batch_context.go:14   0x100225c34     360001c0        TBZ $0, R0, 14(PC)
  batch_context.go:15   0x100225c38     a9047fff        STP (ZR, ZR), 64(RSP)
  batch_context.go:15   0x100225c3c     f9002bff        MOVD ZR, 80(RSP)
  batch_context.go:15   0x100225c40     f94037e4        MOVD 104(RSP), R4
  batch_context.go:15   0x100225c44     a94e1885        LDP 224(R4), (R5, R6)
  batch_context.go:15   0x100225c48     f9407887        MOVD 240(R4), R7
  batch_context.go:15   0x100225c4c     f9002be7        MOVD R7, 80(RSP)
  batch_context.go:15   0x100225c50     a9041be5        STP (R5, R6), 64(RSP)
  batch_context.go:15   0x100225c54     f9402880        MOVD 80(R4), R0
  batch_context.go:15   0x100225c58     910103e1        ADD $64, RSP, R1
  batch_context.go:15   0x100225c5c     b24003e2        ORR $1, ZR, R2
  batch_context.go:15   0x100225c60     aa0203e3        MOVD R2, R3
  batch_context.go:15   0x100225c64     97fde24b        CALL github.com/typomaker/ruleix.newLocalBitmapPool(SB)
  batch_context.go:15   0x100225c68     14000007        JMP 7(PC)
  batch_context.go:17   0x100225c6c     f94037e4        MOVD 104(RSP), R4
  batch_context.go:17   0x100225c70     f9402880        MOVD 80(R4), R0
  batch_context.go:17   0x100225c74     aa1f03e1        MOVD ZR, R1
  batch_context.go:17   0x100225c78     aa1f03e2        MOVD ZR, R2
  batch_context.go:17   0x100225c7c     aa1f03e3        MOVD ZR, R3
  batch_context.go:17   0x100225c80     97fde244        CALL github.com/typomaker/ruleix.newLocalBitmapPool(SB)
  batch_context.go:20   0x100225c84     3940dfe1        MOVBU 55(RSP), R1
  batch_context.go:20   0x100225c88     360000e1        TBZ $0, R1, 7(PC)
  batch_context.go:20   0x100225c8c     f9001fe0        MOVD R0, 56(RSP)
  batch_context.go:21   0x100225c90     f94037e2        MOVD 104(RSP), R2
  batch_context.go:21   0x100225c94     f9401041        MOVD 32(R2), R1
  batch_context.go:21   0x100225c98     97fde2de        CALL github.com/typomaker/ruleix.(*bitmapPool).bindRootInspector(SB)
  batch_context.go:26   0x100225c9c     f9401fe0        MOVD 56(RSP), R0
  batch_context.go:28   0x100225ca0     3940dfe1        MOVBU 55(RSP), R1
  batch_context.go:25   0x100225ca4     f9403fe4        MOVD 120(RSP), R4
  batch_context.go:25   0x100225ca8     f100049f        CMP $1, R4
  batch_context.go:25   0x100225cac     54000061        BNE 3(PC)
  batch_context.go:26   0x100225cb0     b24003e4        ORR $1, ZR, R4
  batch_context.go:26   0x100225cb4     3903c804        MOVB R4, 242(R0)
  batch_context.go:28   0x100225cb8     aa1f03e2        MOVD ZR, R2
  batch_context.go:28   0x100225cbc     aa0103e3        MOVD R1, R3
  batch_context.go:28   0x100225cc0     aa0003e1        MOVD R0, R1
  batch_context.go:28   0x100225cc4     f94037e0        MOVD 104(RSP), R0
  batch_context.go:28   0x100225cc8     f85f83fd        MOVD -8(RSP), R29
  batch_context.go:28   0x100225ccc     f84607fe        MOVD.P 96(RSP), R30
  batch_context.go:28   0x100225cd0     d65f03c0        RET
  batch_context.go:4    0x100225cd4     a90087e0        STP (R0, R1), 8(RSP)
  batch_context.go:4    0x100225cd8     f9000fe2        MOVD R2, 24(RSP)
  batch_context.go:4    0x100225cdc     aa1e03e3        MOVD R30, R3
  batch_context.go:4    0x100225ce0     97f97fa0        CALL runtime.morestack_noctxt.abi0(SB)
  batch_context.go:4    0x100225ce4     a94087e0        LDP 8(RSP), (R0, R1)
  batch_context.go:4    0x100225ce8     f9400fe2        MOVD 24(RSP), R2
  batch_context.go:4    0x100225cec     17ffffa5        JMP github.com/typomaker/ruleix.(*Index[go.shape.struct { github.com/typomaker/ruleix_test.productionDumpOffer; CustomerUUID github.com/google/uuid.UUID "json:\"customer_uuid\""; Activity github.com/typomaker/ruleix_test.productionDumpRange "json:\"activity\""; SlotTime github.com/typomaker/ruleix_test.productionDumpRange "json:\"slot_time\"" },go.shape.[16]uint8]).batchContext(SB)
