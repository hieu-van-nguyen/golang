package main

import (
	"fmt"
	"regexp"
)

func main() {
	re := regexp.MustCompile(`(\w+)=(\d+)`)
	m := re.FindStringSubmatch("count=42")
	fmt.Println(m[0], m[1], m[2])

	named := regexp.MustCompile(`(?P<year>\d{4})-(?P<month>\d{2})`)
	sm := named.FindStringSubmatch("2024-05")
	fmt.Println(sm[named.SubexpIndex("year")], sm[named.SubexpIndex("month")])
}
