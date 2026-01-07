package main

import "testing"

var tagSample = `json:"name,omitempty" binding:"required,max=30,oneof=1 2 3" xml:"-"`
var tagComplex = `json:"user_id" binding:"required" form:"user_id" validate:"min=1,max=100"`

func BenchmarkParseTag(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = parseTag(tagSample)
	}
}

func BenchmarkParseTag_Complex(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = parseTag(tagComplex)
	}
}

func BenchmarkParseTag2(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = parseTag2(tagSample)
	}
}

func BenchmarkParseTag2_Complex(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = parseTag2(tagComplex)
	}
}
