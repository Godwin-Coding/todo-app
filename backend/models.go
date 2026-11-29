package main

// a struct is like a python class with only properties, so new variables can have this type
// field starting with capital letters is a public variable, so the JSON encoder can see them. cannot see if its lowercase
// because we have to make them uppercase, in the json, their keys will be in caps too, so we have that extra `json: __ ` entry so that in the json, they are formatted like how we want, i.e. instead of "ID": 1, itll be "id":1
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}
