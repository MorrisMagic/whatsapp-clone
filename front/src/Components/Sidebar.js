import { MessageSquare, Plus, Search } from "lucide-react";
import React from "react";
import { NavLink } from "react-router-dom";
import { useContacts } from "../context/ContactsContext";

const link = ({ isActive }) =>
  `rounded-full p-2.5 ${isActive ? "bg-gray-200 dark:bg-gray-700" : "text-gray-500"}`;

function Sidebar({ open }) {
  const { contacts, loading } = useContacts();
  return (
    <>
      <nav className="order-last flex justify-around bg-gray-100 p-2 md:order-first md:flex-col md:justify-start md:gap-2 dark:bg-gray-800">
        <NavLink to={"/"} title="Chats" className={link}>
          <MessageSquare />
        </NavLink>
      </nav>
      <aside
        className={`${open ? "hidden md:flex" : "flex"} min-h-0 flex-1 flex-col border-r border-gray-200 md:w-96 md:flex-none dark:border-gray-900`}
      >
        <header className="flex items-center justify-between p-4">
          <h1 className="text-2xl font-bold text-emerald-600">WhatsApp</h1>
          <button title="New chat" className="text-gray-500">
            <Plus />
          </button>
        </header>
        <label className="mx-3 flex items-center gap-2 rounded-full bg-gray-100 px-4 py-2 text-gray-500 dark:bg-gray-800">
          <Search size={18} />
          <input
            className="min-w-0 flex-1 bg-transparent outline-none"
            type="text"
            placeholder="search"
          />
        </label>
        <div className="flex gap-2 p-3 text-sm">
          <button className="rounded-full bg-emerald-100 px-4 py-1 dark:bg-emerald-500">
            ALL
          </button>
          <button className="rounded-full border border-gray-200 px-4 py-1 dark:border-gray-700">
            Unread
          </button>
        </div>
        <ul className="flex-1 overflow-y-auto">
          {contacts.map((user) => {
            return (
              <li key={user.id}>
                <NavLink
                  to={`/chat/${user.id}`}
                  className={({ isActive }) =>
                    `flex items-center gap-3 px-4 py-3 hover:bg-gray-100 dark:hover:bg-gray-800 ${isActive ? "bg-gray-100 dark:bg-gray-800" : ""}`
                  }
                >
                  <span className="grid size-12 shrink-0 place-items-center rounded-full bg-gray-200 text-lg font-semibold text-gray-600">
                    {user.username[0]}
                  </span>
                  <div>
                    <div>
                      <strong>{user.username}</strong>
                    </div>
                  </div>
                </NavLink>
              </li>
            );
          })}
        </ul>
      </aside>
    </>
  );
}

export default Sidebar;
