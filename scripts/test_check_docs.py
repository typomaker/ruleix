"""Regression cases for Markdown constructs used in this repository."""

from pathlib import Path
import unittest

from check_docs import anchors, check_links, markdown


class DocumentationTests(unittest.TestCase):
    def test_heading_ids(self):
        text = "# `Build` and [Search](search.md)\n## Options!\n## Options!"
        self.assertEqual(anchors(markdown(text)), {"build-and-search", "options", "options-1"})

    def test_file_and_fragment_checks(self):
        source = Path("docs/index.md")
        guide = Path("guides/first steps.md")
        text = """
# Overview
[here](#overview)
[guide](../guides/first%20steps.md#getting-started)
[web](https://example.com/guide)
[missing](gone.md)
[typo](../guides/first%20steps.md#getting-stared)
`ruleix.New[Order, string](rule)`
```go
index := ruleix.New[Order, string](rule)
```
"""
        pages = {
            source: list(markdown(text)),
            guide: list(markdown("# Getting started")),
        }
        errors = list(check_links(pages, set(pages)))
        self.assertEqual(len(errors), 2)
        self.assertIn("missing file gone.md", errors[0])
        self.assertIn("missing heading", errors[1])
