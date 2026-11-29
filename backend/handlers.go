package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	//handler that writes a JSON message showing current health of the site
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	//handler that writes a JSON message of "Hello, <user>"
	name := chi.URLParam(r, "name")
	message := "Hello, " + name
	writeJSON(w, http.StatusOK, map[string]string{"message": message})
}

// all handlers have the same default boilerplate format
// w = where to write the response
// r = the incoming requrest
//
//	note: we have * next to the datatype for r, i.e. *http.Request as we make the r parameter a pointer to the original data, not a copy that we are passing into the method. the pointer prevents us from copying a larger struct which at a larger scale can be more costly
//
// we play with w and r using different methods

// GET /api/tasks
func listTasks(w http.ResponseWriter, r *http.Request) {
	//handler that lists all current tasks

	/*
		db.Query runs SQL that returns many rows.
		r.Context() is the request's own context. If the client disconnects halfway through, Go cancels the query instead of wasting the database's time. Always pass r.Context() in handlers.
		The columns are named explicitly instead of *, so their order is guaranteed to match the Scan below.
		ORDER BY id makes the order predictable. Without it, Postgres may return rows in any order.
		rows is a cursor that you step through one row at a time.
	*/
	rows, err := db.Query(r.Context(), "SELECT id, title, done FROM tasks ORDER BY id")
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close() // gives the borrowed connection back to the pool once done. cannot forget this or the connections leak and the pool runs dry and every request hangs

	result := []Task{} // empty slice to collect all the tasks
	for rows.Next() {  // moves to the next row and returns true or false based on whether there's still rows
		var t Task                                 // create an empty Task t for this row for us to eventually append to result
		err := rows.Scan(&t.ID, &t.Title, &t.Done) // copy the current rows columns into the variable t in order, returns an error if there's an error in the process
		if err != nil {                            // error when trying to copy the contents over to t, likely due to type mismatches or NULL values that are not allowed
			serverError(w, err)
			return
		}
		result = append(result, t)
	}
	/*
		error in the process of scanning the rows, likely due to a connection loss
		if there's a connection issue while rows.Next() is running, the error is saved inside the rows object that is currently being scanned and the method will return false, so we do not know if the false that is returned is truly from rows running out or connection issues, calling rows.Err()  allows us to check the rows themselves to see if there is an error saved into the rows, and if so, we can confirm the false being returned is from a server error
	*/
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// POST /api/tasks 		body: {"title": "Learn Go"}
func createTask(w http.ResponseWriter, r *http.Request) {
	// handler that creates tasks

	// step 1. decode: read the JSON body into a struc

	// new variable "input" created with a struct of just the Title. this is the candidate task that is seeking to be added. the client wont hcoose the id and whether its done or not, so we omit those. the only thing they can customise is the title of the task itself
	// after creation `  input = {Title: "" }  ` just exists in memory, waiting for something to be assigned to it
	var input struct {
		Title string `json:"title"`
	}

	// r.Body is the raw JSON text the client sent, eg {"title": "Learn Go"}
	// json.NewDecoder(r.Body) creates a decoder object that reads from that request body, hence r.Body
	// .Decode(&input) parses the text and writes the value straight into input without creating a copy, so after this input is like ` input = { Title: "Learn Go" }  `
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	// step 2. validate

	// so the json the client made is valid and is saved into our input variable, next we have to check if there's every a title to begin with
	if input.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}

	// step 3. if everything is ok, then make the task

	var task Task // empty task to be written into

	/*
		QueryRow returns exactly one row, doesnt return an error
		$1 is a placeholder. pgx sends the SQL and the value separately, and Postgres slots input.Title in safely.
			If the client sent {"title": "Learn Go"}, then input.Title is "Learn Go", and Postgres runs the equivalent of:
				INSERT INTO tasks (title) VALUES ('Learn Go') RETURNING id, title, done
			Never build SQL by joining strings, as in "... VALUES ('" + input.Title + "')". A user could send a title like '); DROP TABLE tasks; -- and run their own SQL against your database. That attack is called SQL injection, and placeholders make it impossible
		.Scan(&task.ID, &task.Title, &task.Done) is the part that would return an error if there is one
		RETURNING sends back the new row, so we learn the id SERIAL generated
	*/
	err := db.QueryRow(r.Context(),
		"INSERT INTO tasks (title) VALUES ($1) RETURNING id, title, done",
		input.Title, //will fill the $1 placeholder
	).Scan(&task.ID, &task.Title, &task.Done)

	if err != nil {
		serverError(w, err)
		return
	}

	// step 4. make the JSON response
	writeJSON(w, http.StatusCreated, task) // 201 = "created"
}

// DELETE /api/tasks/{id}
func deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	/*
		db.Exec runs SQL whose result we dont need as rows
		it returns a command tag (short summary of what happened) and an error, with the error only being for real failures like the db being down
	*/
	tag, err := db.Exec(r.Context(), "DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		serverError(w, err)
		return
	}

	// deleting an ID that doesnt exist in the db is not an error to Postgres, so err would still have a nil value
	// we need a different way it, hence:
	if tag.RowsAffected() == 0 { // look at the tag for the short summary and see how many rows affected. if no rows affected, its an error to us because the row was not found
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// PATCH /api/tasks/{id}		body: {"done": true}
func updateTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	var input struct {
		Title *string `json:"title"`
		Done  *bool   `json:"done"`
		// we use pointers for the types here because we want them to point to what the client inputs in r.Body. without the usage of pointers, if the client doesn't pass in for eg a value for Done, then Go will automatically assign the zero-value which is Done = false for the input, and we will then not know if Done is set as false by the client or by Go. By having pointers, if the client didn't pass in a value for Done, the pointer will point to nothing and will have the value of ` nil `, and we can distinguish properly
	}
	// decode input, check if its a proper json to decode too
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	// check that the title is not empty
	if input.Title != nil && *input.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title cannot be empty"})
		return
	}
	var task Task // to give back to client

	//actually change the db with the SQL command
	// scan the row we changed and save it to the task variable properties to give back to client, with scan returning whether theres an error
	err = db.QueryRow(r.Context(),
		`UPDATE tasks 
	SET title = COALESCE($1::text, title), 
		done  = COALESCE($2::boolean, done) 
	WHERE id = $3 
	RETURNING id, title, done`,
		input.Title, input.Done, id,
	).Scan(&task.ID, &task.Title, &task.Done)

	// if the task cannot be found, then theres a special pgx error for no rows (found), we have to check that with the speical errors method first before our genreal server check if not our rows-not-found error is reported as a server error
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	}
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, task)
}
