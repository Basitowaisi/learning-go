package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type Course struct {
	CourseId    string  `json:"courseid"`
	CourseName  string  `json:"coursename"`
	CoursePrice int     `json:"price"`
	Author      *Author `json:"author"`
}

type Author struct {
	Fullname string `json:"fullname"`
	Website  string `json:"website"`
}

var courses []Course

// helpers
func (c *Course) IsEmpty() bool {
	return c.CourseName == ""
}

func main() {

	fmt.Println("Api Booting up...")

	r := mux.NewRouter()
	courses = append(courses, Course{
		CourseId:    "1",
		CourseName:  "Reactjs",
		CoursePrice: 299,
		Author: &Author{
			Fullname: "Basit",
			Website:  "go.dev",
		},
	}, Course{
		CourseId:    "1",
		CourseName:  "MERN",
		CoursePrice: 199,
		Author: &Author{
			Fullname: "Basit 2",
			Website:  "go2.dev",
		},
	})

	//listen to port

	r.HandleFunc("/", serveHome).Methods("GET")
	r.HandleFunc("/courses", getAllCourses).Methods("GET")
	r.HandleFunc("/course/{id}", getOneCourse).Methods("GET") //same as in params
	r.HandleFunc("/", createOneCourse).Methods("POST")
	r.HandleFunc("/course/{id}", updateOneCourse).Methods("PUT")
	r.HandleFunc("/course/{id}", deleteCourse).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":4000", r))

}

// controllers
func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(`<h1>Welcome to api by Basit</h1>`))
}

func getAllCourses(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courses)
}

func getOneCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	fmt.Println(params)

	for _, course := range courses {
		if course.CourseId == params["id"] {
			json.NewEncoder(w).Encode(course)
			return
		}
	}

	json.NewEncoder(w).Encode("No course found with given id")
	return

}

func createOneCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Body == nil {
		json.NewEncoder(w).Encode("Please send some data")
		return
	}

	var course Course

	_ = json.NewDecoder(r.Body).Decode(&course)

	if course.IsEmpty() {
		json.NewEncoder(w).Encode("Please send some data 2")
		return
	}

	for _, v := range courses {
		if course.CourseName == v.CourseName {
			json.NewEncoder(w).Encode("Duplicate course")
			return
		}
	}

	rand.NewSource(time.Now().UnixNano())
	course.CourseId = strconv.Itoa(rand.Intn(100))

	courses = append(courses, course)

	json.NewEncoder(w).Encode(course)
	return

}

func updateOneCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for i, v := range courses {
		if v.CourseId == params["id"] {
			courses = append(courses[:i], courses[i+1:]...)
			var course Course
			_ = json.NewDecoder(r.Body).Decode(&course)
			course.CourseId = params["id"]
			courses = append(courses, course)
			json.NewEncoder(w).Encode(course)
			return
		}
	}
	json.NewEncoder(w).Encode("Course id not found")
}

func deleteCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	isDeleted := false

	for i, v := range courses {
		if v.CourseId == params["id"] {
			courses = append(courses[:i], courses[i+1:]...)
			isDeleted = true
			break

		}
	}

	if isDeleted {
		json.NewEncoder(w).Encode(courses)
		return
	}
	json.NewEncoder(w).Encode("Course id not found")
}
