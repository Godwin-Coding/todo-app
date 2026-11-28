package main

import (
	"sync"
)

// a struct is like a python class with only properties, so new variables can have this type
// field starting with capital letters is a public variable, so the JSON encoder can see them. cannot see if its lowercase
// because we have to make them uppercase, in the json, their keys will be in caps too, so we have that extra `json: __ ` entry so that in the json, they are formatted like how we want, i.e. instead of "ID": 1, itll be "id":1
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// declaration of global variables to be used by all handlers
var (
	tasks  = []Task{} // temporary "database" []Task is like a resizable list, of Task datatypes. {} is the intitial value, which is empty
	nextID = 1        // dont need to declare the int type because it can be inferred inside the var
	mu     sync.Mutex // special "lock" which enables requests to be handled one at a time without clashes and corruption. by default, it has a zero value of being in an unlocked state, so a request can come in and be processed
)
