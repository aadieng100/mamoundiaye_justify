package main

import (
	"fmt"
	"testing"
)

func TestGoreoded(t *testing.T) {
	var tests = []struct {
		name   string
		input  string
		banner  string
	}{
		{
			"cas 1",
			"hello",
			"standard",
		},
		{
			"cas 2",
			"hello world",
			"shadow",
		},
		{
			"cas 4",
			"nice 2 meet you",
			"thinkertoy",
		},
		{
			"cas 5",
			"123",
			"shadow",
		},
		{
			"cas 6",
			"/(\")",
			"thinkertoy",
		},
		{
			"cas 7",
			"ABCDEFGHIJKLMNOPQRSTUVWXYZ",
			"shadow",
		},{
			"cas 8",
			"\"#$%&/()*+,-./",
			"thinkertoy",
		},
		{
			"cas 9",
			"AlpapiE",
			"fire",
		},
		{
			"cas 10",
			")(*&?/1998",
			"fire",
		},
	}
	trouve := 0

	for _, v := range tests {
		result := TestF(v.input,v.banner)
		// fmt.Println(result)
		if !verifACSIItest(result) {
			t.Error("❌ Test Failed: ",v.name)
			trouve++
		} else {
			fmt.Println("✅ Test Succeeded ", v.name)

		}
	}
	println()
	println()
	t.Logf("❌ %d sur %d", trouve, len(tests))
	println()
}
