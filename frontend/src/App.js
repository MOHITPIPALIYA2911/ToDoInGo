import React, { useState, useEffect } from "react";
import axios from "axios";

function App() {
  const [tasks, setTasks] = useState([]);
  const [newTask, setNewTask] = useState("");

  useEffect(() => {
    fetchTasks();
  }, []);

  const fetchTasks = async () => {
  try {
    const res = await axios.get("http://localhost:8080/tasks");
    setTasks(res.data || []); // fallback to empty array
  } catch (err) {
    console.error("Error fetching tasks:", err);
    setTasks([]);
  }
};


  const addTask = async () => {
    if (!newTask.trim()) return;
    await axios.post("http://localhost:8080/tasks", { name: newTask });
    setNewTask("");
    fetchTasks();
  };

  const completeTask = async (id) => {
    await axios.put(`http://localhost:8080/tasks/${id}`);
    fetchTasks();
  };

  const deleteTask = async (id) => {
    await axios.delete(`http://localhost:8080/tasks/${id}`);
    fetchTasks();
  };

  return (
    <div className="min-h-screen bg-gradient-to-r from-indigo-500 via-purple-500 to-pink-500 flex items-center justify-center">
      <div className="bg-white shadow-2xl rounded-2xl p-8 w-[400px]">
        <h1 className="text-3xl font-bold text-center text-indigo-600 mb-6">
          To-Do App
        </h1>

        {/* Input Section */}
        <div className="flex mb-6">
          <input
            type="text"
            placeholder="Add a new task..."
            value={newTask}
            onChange={(e) => setNewTask(e.target.value)}
            className="flex-1 p-3 rounded-l-lg border-2 border-indigo-400 focus:outline-none"
          />
          <button
            onClick={addTask}
            className="bg-indigo-600 text-white px-4 py-3 rounded-r-lg hover:bg-indigo-700 transition"
          >
            Add
          </button>
        </div>

        {/* Task List */}
        <ul className="space-y-3">
  {tasks && tasks.length > 0 ? (
    tasks.map((t) => (
      <li
        key={t.id}
        className={`flex justify-between items-center p-3 rounded-lg shadow ${
          t.isDone ? "bg-green-100 line-through text-gray-500" : "bg-gray-100"
        }`}
      >
        <span>{t.name}</span>
        <div className="space-x-2">
          {!t.isDone && (
            <button
              onClick={() => completeTask(t.id)}
              className="px-3 py-1 text-sm bg-green-500 text-white rounded hover:bg-green-600 transition"
            >
              ✔
            </button>
          )}
          <button
            onClick={() => deleteTask(t.id)}
            className="px-3 py-1 text-sm bg-red-500 text-white rounded hover:bg-red-600 transition"
          >
            ❌
          </button>
        </div>
      </li>
    ))
  ) : (
    <li className="text-gray-500 text-center">No tasks yet!</li>
  )}
</ul>

      </div>
    </div>
  );
}

export default App;
