package task5

import "testing"

func TestPhoneBook(t *testing.T) {
	pb := NewPhoneBook()
	if pb == nil {
		t.Fatal("NewPhoneBook вернула nil")
	}
	if Count(pb) != 0 {
		t.Errorf("пустая книга: Count = %d", Count(pb))
	}

	AddContact(pb, "ann", "111")
	AddContact(pb, "bob", "222")
	if Count(pb) != 2 {
		t.Errorf("Count = %d, want 2", Count(pb))
	}

	phone, ok := Find(pb, "ann")
	if !ok || phone != "111" {
		t.Errorf("Find(ann) = (%q, %v)", phone, ok)
	}
	if _, ok := Find(pb, "nobody"); ok {
		t.Error("Find(nobody) = true")
	}

	// обновление
	AddContact(pb, "ann", "333")
	if phone, _ := Find(pb, "ann"); phone != "333" {
		t.Errorf("после обновления: %q", phone)
	}
	if Count(pb) != 2 {
		t.Errorf("обновление изменило Count: %d", Count(pb))
	}

	RemoveContact(pb, "bob")
	if Count(pb) != 1 {
		t.Errorf("после Remove: Count = %d", Count(pb))
	}
	RemoveContact(pb, "bob") // повторное — no-op
}

func TestNilSafety(t *testing.T) {
	AddContact(nil, "a", "1")
	RemoveContact(nil, "a")
	if _, ok := Find(nil, "a"); ok {
		t.Error("Find(nil) = true")
	}
	if Count(nil) != 0 {
		t.Errorf("Count(nil) = %d", Count(nil))
	}
}
