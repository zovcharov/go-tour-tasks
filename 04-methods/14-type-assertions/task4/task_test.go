package task4

import "testing"

var data = map[string]any{
	"name":   "Alice",
	"age":    30,
	"admin":  true,
	"address": map[string]any{
		"city": "Moscow",
		"geo": map[string]any{
			"lat": "55.75",
		},
	},
	"tags": []string{"go", "dev"},
}

func TestGetters(t *testing.T) {
	if s, ok := GetString(data, "name"); !ok || s != "Alice" {
		t.Errorf("GetString(name) = (%q, %v)", s, ok)
	}
	if _, ok := GetString(data, "age"); ok {
		t.Error("GetString(age) = true — там int")
	}
	if n, ok := GetInt(data, "age"); !ok || n != 30 {
		t.Errorf("GetInt(age) = (%d, %v)", n, ok)
	}
	if b, ok := GetBool(data, "admin"); !ok || !b {
		t.Errorf("GetBool(admin) = (%v, %v)", b, ok)
	}
	if _, ok := GetMap(data, "address"); !ok {
		t.Error("GetMap(address) = false")
	}
	if _, ok := GetString(data, "missing"); ok {
		t.Error("GetString(missing) = true")
	}
	if _, ok := GetInt(nil, "x"); ok {
		t.Error("GetInt(nil) = true")
	}
}

func TestGetNestedString(t *testing.T) {
	if s, ok := GetNestedString(data, "address", "city"); !ok || s != "Moscow" {
		t.Errorf("city = (%q, %v)", s, ok)
	}
	if s, ok := GetNestedString(data, "address", "geo", "lat"); !ok || s != "55.75" {
		t.Errorf("lat = (%q, %v)", s, ok)
	}
	if _, ok := GetNestedString(data, "address", "zip"); ok {
		t.Error("несуществующий ключ = true")
	}
	if _, ok := GetNestedString(data, "name", "x"); ok {
		t.Error("путь сквозь строку = true")
	}
	if _, ok := GetNestedString(data); ok {
		t.Error("пустой путь = true")
	}
}
