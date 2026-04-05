package apex

import (
	"context"
	"testing"

	sitter "github.com/smacker/go-tree-sitter"
)

func TestApexClass(t *testing.T) {
	src := []byte(`public class AccountService {
    public Account getAccount(Id accountId) {
        return [SELECT Id, Name FROM Account WHERE Id = :accountId];
    }
}`)
	p := sitter.NewParser()
	p.SetLanguage(GetLanguage())
	tree, err := p.ParseCtx(context.Background(), nil, src)
	if err != nil {
		t.Fatal(err)
	}
	root := tree.RootNode()
	if root.Type() != "parser_output" {
		t.Fatalf("expected parser_output root, got %s", root.Type())
	}
	if root.ChildCount() == 0 {
		t.Fatal("expected children in parsed tree")
	}
	// First child should be class_declaration
	classNode := root.Child(0)
	if classNode.Type() != "class_declaration" {
		t.Fatalf("expected class_declaration, got %s", classNode.Type())
	}
}

func TestApexTrigger(t *testing.T) {
	src := []byte(`trigger AccountTrigger on Account (before insert, before update) {
    for (Account acc : Trigger.new) {
        acc.Name = acc.Name.toUpperCase();
    }
}`)
	p := sitter.NewParser()
	p.SetLanguage(GetLanguage())
	tree, err := p.ParseCtx(context.Background(), nil, src)
	if err != nil {
		t.Fatal(err)
	}
	root := tree.RootNode()
	if root.ChildCount() == 0 {
		t.Fatal("expected children in parsed trigger tree")
	}
}
