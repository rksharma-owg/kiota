package repro_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"example.com/repro/client/models"
	abstore "github.com/microsoft/kiota-abstractions-go/store"
	kiotajson "github.com/microsoft/kiota-serialization-json-go"
)

func TestUnionCollectionRoundTrips(t *testing.T) {
	const contentType = "application/json"
	payload := []byte(`{"included":[{"type":"cat","meows":true},{"type":"dog","barks":false}]}`)
	parser := abstore.NewBackingStoreParseNodeFactory(kiotajson.NewJsonParseNodeFactory())
	node, err := parser.GetRootParseNode(contentType, payload)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := node.GetObjectValue(models.CreateEnvelopeFromDiscriminatorValue)
	if err != nil {
		t.Fatal(err)
	}
	value := parsed.(models.Envelopeable)
	included := value.GetIncluded()
	if len(included) != 2 || included[0].GetCat() == nil || included[1].GetDog() == nil {
		t.Fatalf("discriminator did not select cat then dog: %+v", included)
	}
	writer := kiotajson.NewJsonSerializationWriter()
	if err := writer.WriteObjectValue("", value); err != nil {
		t.Fatal(err)
	}
	output, err := writer.GetSerializedContent()
	if err != nil {
		t.Fatal(err)
	}
	var expected, actual any
	if err := json.Unmarshal(payload, &expected); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(output, &actual); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("round trip produced %s; expected %s", output, payload)
	}
}

func TestConstructorSkipsComposedDefault(t *testing.T) {
	if size := models.NewEnvelope().GetSize(); size != nil {
		t.Fatalf("expected no constructor default for composed size, got %v", size)
	}
}
