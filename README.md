# go-tree-sitter-apex

Go bindings for the [tree-sitter-sfapex](https://github.com/aheber/tree-sitter-sfapex) grammar, providing tree-sitter parsing for Salesforce Apex (`.cls`, `.trigger` files).

Compatible with [go-tree-sitter](https://github.com/smacker/go-tree-sitter).

## Install

```
go get github.com/lynxbat/go-tree-sitter-apex
```

## Usage

```go
import (
    sitter "github.com/smacker/go-tree-sitter"
    apex "github.com/lynxbat/go-tree-sitter-apex"
)

parser := sitter.NewParser()
parser.SetLanguage(apex.GetLanguage())
tree, _ := parser.ParseCtx(ctx, nil, sourceCode)
```

## Grammar version

`parser.c` generated from [tree-sitter-sfapex](https://github.com/aheber/tree-sitter-sfapex) commit `3597575a4297` (2025-02-13, v2.4.1).

## License

MIT. See [LICENSE](LICENSE).

Generated parser code is from tree-sitter-sfapex (MIT, Copyright Anthony Heber). See [NOTICE](NOTICE).
