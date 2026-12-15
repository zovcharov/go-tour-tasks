package task4

// Encoder — кодировщик значений.
type Encoder interface {
	Encode(v string) string
}

// JSONEncoder — простой JSON-кодировщик.
type JSONEncoder struct{}

// Encode кодирует значение.
func (JSONEncoder) Encode(v string) string {
	// TODO
	return ""
}

// OrDefault возвращает e или def, если e — nil.
func OrDefault(e Encoder, def Encoder) Encoder {
	// TODO
	return nil
}

// EncodeSafe кодирует значение безопасно.
func EncodeSafe(e Encoder, v string) string {
	// TODO
	return ""
}

// FirstNonNil возвращает первый не-nil энкодер.
func FirstNonNil(encoders ...Encoder) Encoder {
	// TODO
	return nil
}
