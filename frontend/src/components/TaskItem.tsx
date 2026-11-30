import type { Task } from "../types"; // pulls out the Task interface from types.ts so we can use it in this file

// describe the data this component expects from its parent: one field (task) of type Task
interface TaskItemProps {
  task: Task;
}

/*
export default --> this component is the file's main export, so other files can write ` import TaskItem(...) from ... `
function TaskItem --> a component is a function that returns UI. capital T is required as React treats lowercase names as HTML tags
{ task }: TaskItemProps ) --> React calls the component with one argument -- the object holding all the properties, eg: { task: { id: 1, title: "Learn Go", done: true } }.
    { task } destructures it, pulling the task field into its own variable. Without destructuring you'd write function TaskItem(props: TaskItemProps) and then props.task everywhere.
     : TaskItemProps is the type annotation for that object. Remember the TypeScript order: name first, then : and the type.

style={ {...} } --> the outer braces switch to code mode, and the inner braces are a JavaScript object holding the CSS
*/
export default function TaskItem({ task }: TaskItemProps ) {
  return (
    <li>
        <input type="checkbox" checked={task.done} readOnly />
        <span style={ {textDecoration: task.done ? "line-through" : "none"} }>{task.title}</span>
    </li>
  );
}
