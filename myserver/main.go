package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func main() {

	MakeGetRequest()

	fmt.Println("Post request with json")
	MakePostJsonRequest()

	fmt.Println("Post request with form url encode")
	MakePostFormDataRequest()

}

func MakePostFormDataRequest() {
	const myUrl = "http://localhost:8000/postform"
	data := url.Values{}
	data.Add("firstname", "basit")
	data.Add("lastname", "bashir")
	data.Add("email", "basit@pro.dev")

	response, err := http.PostForm(myUrl, data)
	CheckNilError(err)
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	CheckNilError(err)

	fmt.Println("Response is: ", string(content))

}

func MakePostJsonRequest() {
	const myUrl = "http://localhost:8000/post"
	// fake json payload
	requestBody := strings.NewReader(`{
		"coursename":"lets go with golang",
		"price": 0,
		"platform": "learncodeonline.in"
	}`)

	response, err := http.Post(myUrl, "application/json", requestBody)
	CheckNilError(err)
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	CheckNilError(err)
	fmt.Println("Content is: ", string(content))

}

func MakeGetRequest() {

	const myUrl = "http://localhost:8000/get"

	response, err := http.Get(myUrl)
	CheckNilError(err)
	defer response.Body.Close()

	fmt.Println("Status Code: ", response.StatusCode)
	fmt.Println("Content length: ", response.ContentLength)
	content, err := io.ReadAll(response.Body)
	CheckNilError(err)
	// fmt.Println("Content: ", string(content))

	var responseString strings.Builder
	byteCount, _ := responseString.Write(content)

	fmt.Println("ByteCount is ", byteCount)
	fmt.Println("Content is ", responseString.String())

}

func CheckNilError(err error) {
	if err != nil {
		panic(err)
	}
}
