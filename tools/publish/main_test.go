package main

import "testing"

func TestNewer(t *testing.T) {
	order := []string{"0.9.0", "1.0.0-beta.1", "1.0.0-beta.2", "1.0.0", "1.2.0", "1.10.0"}
	for i, a := range order {
		for j, b := range order {
			if newer(a, b) != (i > j) {
				t.Errorf("newer(%s, %s) = %v", a, b, i <= j)
			}
		}
	}
}
