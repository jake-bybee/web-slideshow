package faces

import (
	"math"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	values := make([]float64, EmbeddingSize)
	values[0] = 3
	values[1] = 4
	got, err := Normalize(values)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(float64(got[0])-0.6) > 0.0001 || math.Abs(float64(got[1])-0.8) > 0.0001 {
		t.Fatalf("normalized: %v %v", got[0], got[1])
	}

	if _, err := Normalize(values[:10]); err == nil {
		t.Fatal("expected short embedding to fail")
	}
	values[0] = 0
	values[1] = 0
	if _, err := Normalize(values); err == nil {
		t.Fatal("expected zero embedding to fail")
	}
}

func TestVectorLiteral(t *testing.T) {
	literal := VectorLiteral([]float32{0.5, -1})
	if literal != "[0.5,-1]" && !strings.HasPrefix(literal, "[0.5,-1]") {
		t.Fatal(literal)
	}
}
