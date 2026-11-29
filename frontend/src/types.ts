export interface Task {
  id: number;
  title: string;
  done: boolean;
}

/*
interface Task { ... } describes the shape of an object: which fields it has, and their types. It's TypeScript's version of your Go struct.
The field names match your JSON tags (id, title, done), not the Go field names. The frontend only ever sees JSON.
number covers all numbers; TypeScript has no separate int. string and boolean are what you'd expect.
This interface and models.go are a contract. If you change one, change the other, or TypeScript can't protect you.
Unlike Go, TypeScript types only exist while you're coding. They catch mistakes in your editor, then disappear when the code runs in the browser.
*/
