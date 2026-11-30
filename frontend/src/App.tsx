import type { Task } from "./types";
import TaskItem from "./components/TaskItem";

// const is a variable that can't be reassigned. Use it by default; let is the version that can change
const sampleTasks: Task[] = [ // an array of tasks
  { id: 1, title: "Learn Go", done: true }, 
  { id: 2, title: "Learn React", done: false},
  { id: 3, title: "Build the CVWO app", done: false },
];

/* 
components in React must return one outer element, here that is main
curly braces { } inside switch back to normal TS code instead of the html style code
<array>.map( element => output based on element )
key is required on items in a list
*/
function App() {
  return (
    <main>
      <h1>My Tasks</h1>
      <ul>
        {sampleTasks.map((task) => (
          <TaskItem task={task} key={task.id} />
        ))}
      </ul>
    </main>
  );
}

export default App;
