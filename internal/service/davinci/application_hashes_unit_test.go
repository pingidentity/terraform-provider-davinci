package davinci

import (
	"reflect"
	"strings"
	"testing"

	dv "github.com/samir-gandhi/davinci-client-go/davinci"
)

func TestFlattenAPIKeyHashes(t *testing.T) {
	prodHash := "sha256:" + strings.Repeat("a", 64)
	testHash := "sha256:" + strings.Repeat("b", 64)
	actual := flattenAPIKeyHashes(&dv.APIKeys{ProdHash: &prodHash, TestHash: &testHash})
	expected := map[string]interface{}{"prod": prodHash, "test": testHash}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected hash-only mapping, got %#v", actual)
	}
}

func TestFlattenAPIKeyHashesNoHashSupport(t *testing.T) {
	if actual := flattenAPIKeyHashes(nil); len(actual) != 0 {
		t.Fatalf("nil API-key parents should produce an empty map: %#v", actual)
	}

	prod, test := "prodValue", "testValue"
	if actual := flattenAPIKeyHashes(&dv.APIKeys{Prod: &prod, Test: &test}); len(actual) != 0 {
		t.Fatalf("responses without fingerprints should produce no hashes: %#v", actual)
	}
}
