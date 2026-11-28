CREATE TABLE IF NOT EXISTS tasks (
    id    SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    done  BOOLEAN NOT NULL DEFAULT FALSE
);


/*
---------------------------------running postgresql in terminal------------------------------------

sudo service postgresql start
sudo service postgresql status   # should say "online" or "active"

    After a WSL restart, run the start command again. (If it says "active" already, you're set.)

psql "postgres://todo:todo@localhost:5432/todo" -f schema.sql

    to start the server and to write SQL lines in the terminal

\q 
    Leave psql


--------------------------------- COMMON COMMANDS FOR SQL----------------------------------------
CREATE TABLE tasks (
    id    SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    done  BOOLEAN NOT NULL DEFAULT FALSE
);

    CREATE TABLE tasks (...) makes a table, which is like a spreadsheet: each row is a task, and each column is a field.
    id SERIAL PRIMARY KEY:
    SERIAL is an integer that auto-increments: Postgres hands out 1, 2, 3… itself. It replaces your nextID counter.
    PRIMARY KEY means the value uniquely identifies each row, so no two tasks can share an id.
    title TEXT NOT NULL: TEXT is a string of any length, and NOT NULL means every row must have a title. That's validation built into the database itself.
    done BOOLEAN NOT NULL DEFAULT FALSE: if an insert doesn't mention done, it becomes false.



INSERT INTO tasks (title) VALUES ('Learn Go');        -- create
INSERT INTO tasks (title) VALUES ('Learn React');
SELECT * FROM tasks;                                   -- read all
SELECT * FROM tasks WHERE done = false;                -- read with a filter
UPDATE tasks SET done = true WHERE id = 1;             -- update
DELETE FROM tasks WHERE id = 2;                        -- delete
SELECT * FROM tasks;



    INSERT INTO ... VALUES ...          <=>         createTask
    SELECT * FROM tasks                 <=>         listTasks
    UPDATE ... SET ... WHERE id = ...   <=>         updateTask
    DELETE FROM ... WHERE id = ...      <=>         deleteTask
*/
