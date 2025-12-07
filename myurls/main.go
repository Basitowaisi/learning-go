package main

import (
	"fmt"
	"net/url"
)

var urlWebsite string = "https://test.com:8080/learn?course_name=reactjs&payment_id=123kk"

func main() {

	data, _ := url.Parse(urlWebsite)

	fmt.Println(data.Scheme)
	fmt.Println(data.Host)
	fmt.Println(data.Path)
	fmt.Println(data.Port())
	fmt.Println(data.RawQuery)

	qparams := data.Query()

	fmt.Printf("Type of query params are %T\n", qparams)
	fmt.Println(qparams)
	fmt.Println(qparams["course_name"])

	for k, v := range qparams {
		fmt.Printf("Key %v, value %v\n", k, v)
	}

	partsOfUrl := &url.URL{
		Scheme:   "https",
		Host:     "local.dev",
		Path:     "/learn",
		RawQuery: "user=basit",
	}

	anotherUrl := partsOfUrl.String()

	fmt.Println("Another url", anotherUrl)

}
