const API_URL = "http://localhost:8080/todos";

document.addEventListener("DOMContentLoaded", () => {
  document.getElementById("addBtn").addEventListener("click", addTodo);
  loadTodos();
});

function loadTodos() {
  fetch(API_URL)
    .then(res => res.json())
    .then(data => {
      const list = document.getElementById("todoList");
      const emptyMsg = document.getElementById("emptyMsg");

      list.innerHTML = "";
      if (!data || data.length === 0) {
        emptyMsg.style.display = "block";
        return;
      }
      emptyMsg.style.display = "none";

      data.forEach(todo => {
        const li = document.createElement("li");
        li.textContent = todo.task;
        list.appendChild(li);
      });
    });
}

function addTodo() {
  const input = document.getElementById("taskInput");
  const task = input.value.trim();
  if (!task) return;

  fetch(API_URL, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ task })
  }).then(() => {
    input.value = "";
    loadTodos();
  });
}
