package iri_test

import (
	"fmt"

	iri "github.com/stigsb/goiri"
)

func ExampleParse() {
	i, err := iri.Parse("http://foo.com/bar/baz?q#f")
	if err != nil {
		panic(err)
	}
	authority, _ := i.Authority()
	query, _ := i.Query()
	fragment, _ := i.Fragment()
	fmt.Println(i.Scheme(), authority, i.Path(), query, fragment)
	// Output: http foo.com /bar/baz q f
}

func ExampleIRI_Resolve() {
	base, err := iri.Parse("http://foo.com/bar/baz")
	if err != nil {
		panic(err)
	}
	i, err := base.Resolve("bat#foo")
	if err != nil {
		panic(err)
	}
	fmt.Println(i)
	// Output: http://foo.com/bar/bat#foo
}

func ExampleRef_Resolve() {
	base, err := iri.ParseRef("../bar/baz")
	if err != nil {
		panic(err)
	}
	r, err := base.Resolve("bat#foo")
	if err != nil {
		panic(err)
	}
	fmt.Println(r, r.IsAbsolute())
	// Output: ../bar/bat#foo false
}

func ExampleIRI_Relativize() {
	base, _ := iri.Parse("http://foo.com/bar/baz")
	i, _ := iri.Parse("http://foo.com/bar/bat#foo")
	r, err := base.Relativize(i)
	if err != nil {
		panic(err)
	}
	fmt.Println(r)
	// Output: bat#foo
}
