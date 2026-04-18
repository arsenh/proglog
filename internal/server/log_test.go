package server

import "testing"

func TestLog(t *testing.T) {
	log := NewLog()

	payload := "Hello World!"

	offset, err := log.Append(Record{
		Value:  []byte(payload),
		Offset: 0,
	})

	if err != nil {
		t.Errorf("Append failed with error")
	}

	record, err := log.Read(offset)
	if err != nil || err == ErrOffsetNotFound {
		t.Errorf("Read failed with error")
	}

	readData := string(record.Value)

	if readData != payload {
		t.Errorf("Read give wrong value, excepted %s, got %s", payload, readData)
	}
}
