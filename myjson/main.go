package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string   `json:"course_name"` //aliasing fields in json
	Price    int      `json:"price"`
	Platform string   `json:"website"`
	Password string   `json:"-"`              // - removes password from json data
	Tags     []string `json:"tags,omitempty"` //removes empty
}

func main() {

	EncodeJson()
	DecodeJson()

}

func DecodeJson() {
	jsonDataFromWeb := []byte(`{
    	"course_name": "ReactJS",
    	"price": 90,
    	"website": "http://course.dev",
   		"tags": ["web dev","js"]
    }`)

	var courses course

	checkValid := json.Valid(jsonDataFromWeb)

	if checkValid {
		fmt.Println("JSON is valid")
		json.Unmarshal(jsonDataFromWeb, &courses)
		fmt.Printf("%#v\n", courses)
	} else {
		fmt.Println("JSON was not valid")
	}

	// add data to a key value pair

	var myOnlineData map[string]interface{} //interface{} here because we are not sure about the value type

	json.Unmarshal(jsonDataFromWeb, &myOnlineData)

	fmt.Println(myOnlineData)

	for k, v := range myOnlineData {
		fmt.Printf("key is %v, value is %v and type is %T\n", k, v, v)
	}

}

func EncodeJson() {

	courses := []course{
		{"ReactJS", 90, "http://course.dev", "abc123", []string{"web dev", "js"}},
		{"Node", 190, "http://course.dev", "abc190", []string{"web dev", "js"}},
		{"Angular", 290, "http://course.dev", "abc290", []string{"web dev", "js"}},
		{"Vue", 390, "http://course.dev", "abc390", nil},
	}

	// finalJson, err := json.Marshal(courses)
	finalJson, err := json.MarshalIndent(courses, "", "\t")

	if err != nil {
		panic(err)
	}

	fmt.Printf("%s\n", finalJson)

}
