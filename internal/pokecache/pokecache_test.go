package pokecache

import (
	"testing"
)

func TestAddAndGet(t *testing.T) {
	c := NewCache()
	key := "https://pokeapi.co/api/v2/location-area"
	data := []byte(`{"name":"canalave-city-area"}`)
	c.Add(key, data)

	result, ok := c.Get(key)
	if !ok {
		t.Fatalf("expected to find: %q", key)
	}

	expected := data
	actual := result

	if string(expected) != string(actual) {
		t.Errorf("expected %q, got %q", string(expected), string(actual))
	}

}

func TestFindMissingBook(t *testing.T) {
	c := NewCache()

	result, ok := c.Get("https://pokeapi.co/api/v2/pokemon/missingno")
	if ok {
		t.Errorf("expected %q to be missing", "https://pokeapi.co/api/v2/pokemon/missingno")
	}
	if result != nil {
		t.Errorf("expected empty result, got %q", result)
	}
}

func TestReplaceValue(t *testing.T) {
	c := NewCache()

	key := "https://pokeapi.co/api/v2/location-area"

	c.Add(key, []byte(`{"name":"pikachu"}`))
	c.Add(key, []byte(`{"name":"raichu"}`))

	result, ok := c.Get("https://pokeapi.co/api/v2/location-area")

	if !ok {
		t.Fatalf("expected to find: %q", `{"name":"raichu"}`)
	}
	expected := `{"name":"raichu"}`
	actual := result

	if string(expected) != string(actual) {
		t.Errorf("expected %q, got %q", string(expected), string(actual))
	}
}

func TestDifferentKeys(t *testing.T) {
	c := NewCache()

	key1 := "https://pokeapi.co/api/v2/location-area"
	key2 := "https://pokeapi.co/api/v2/location-area?offset=20"

	data1 := []byte(`{"name":"canalave-city-area"}`)
	data2 := []byte(`{"name":"eterna-city-area"}`)

	c.Add(key1, data1)
	c.Add(key2, data2)

	result, ok := c.Get(key1)
	if !ok {
		t.Fatalf("expected to find: %q", key1)
	}

	expected := data1
	actual := result

	if string(expected) != string(actual) {
		t.Errorf("expected %q, got %q", string(expected), string(actual))
	}

	result, ok = c.Get(key2)
	if !ok {
		t.Fatalf("expected to find: %q", key2)
	}

	expected = data2
	actual = result

	if string(expected) != string(actual) {
		t.Errorf("expected %q, got %q", string(expected), string(actual))
	}
}
