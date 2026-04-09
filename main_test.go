package main

import "testing"

func TestBuildSearchURLDefaultCategory(t *testing.T) {
	got := buildSearchURL("www", "macbook", "12800", 25, 0, 0, 0, 0)
	want := "https://www.bazos.cz/search.php?cenado=&cenaod=&hledat=macbook&hlokalita=12800&humkreis=25&kitx=ano&order=&rubriky=www"
	if got != want {
		t.Fatalf("unexpected search url:\nwant: %s\n got: %s", want, got)
	}
}

func TestBuildSearchURLCategoryPageAndPrice(t *testing.T) {
	got := buildSearchURL("pc", "macbook", "12800", 25, 10000, 25000, 40, 1)
	want := "https://pc.bazos.cz/?cenado=25000&cenaod=10000&crp=40&hledat=macbook&hlokalita=12800&humkreis=25&kitx=ano&order=1"
	if got != want {
		t.Fatalf("unexpected category search url:\nwant: %s\n got: %s", want, got)
	}
}

func TestWantsHelp(t *testing.T) {
	if !wantsHelp([]string{"--help"}) {
		t.Fatal("expected wantsHelp to detect --help")
	}
	if !wantsHelp([]string{"foo", "-h"}) {
		t.Fatal("expected wantsHelp to detect -h")
	}
	if wantsHelp([]string{"foo"}) {
		t.Fatal("did not expect wantsHelp to trigger")
	}
}
