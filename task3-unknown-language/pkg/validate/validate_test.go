package validate

import "testing"

func TestValidatorSingleton(t *testing.T) {
	v1 := Validator()
	v2 := Validator()
	if v1 != v2 {
		t.Fatal("expected singleton validator")
	}
}
