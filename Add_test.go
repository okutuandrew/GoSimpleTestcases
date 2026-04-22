package main

import "testing"

type Testcases struct {
	first, second int
	output        int
}

func TestAdd(t *testing.T) {

	Tests := []Testcases{
		{5,6,11},{7,7,14},{0,0,0},{-1,-1,-2},
		}


		for _,TC := range Tests {
			result := Add(TC.first, TC.second)
			if result != TC.output {
		t.Errorf("FAILED: expected %d, got %d", TC.output, result)
	}
		}
}