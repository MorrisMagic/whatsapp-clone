import { ArrowLeft, SendHorizontal, Trash2 } from "lucide-react";
import React, { useEffect, useRef, useState } from "react";
import { Link, useParams } from "react-router-dom";
import { useContacts } from "../context/ContactsContext";
import { useAuth } from "../context/AuthContext";
import axios from "axios";

function ChatPage() {
  const { id } = useParams();
  const { contacts } = useContacts();
  const { user } = useAuth();
  const [messages, setMessages] = useState([]);
  const [msg, setmsg] = useState("");
  const contact = contacts.find((user) => user.id === Number(id));
  const ws = useRef(null);
  const messageRef = useRef(null);

  useEffect(() => {
    const socket = new WebSocket("ws://localhost:8080/ws");
    ws.current = socket;
    socket.onopen = () => {
      console.log("conncted");
    };
    socket.onmessage = (event) => {
      const receovedMessage = JSON.parse(event.data);
      setMessages((prev) => [...prev, receovedMessage]);
      console.log("messages");
    };
    socket.onclose = () => {
      console.log("Disconncted");
    };
    return () => {
      socket.close();
    };
  }, []);
  useEffect(() => {
    const fetchMsgs = async () => {
      try {
        const res = await axios.get(`http://localhost:8080/api/messages/${id}`);
        setMessages(res.data.messages);
      } catch (error) {
        console.log(error);
      }
    };
    fetchMsgs();
  }, [id]);
  useEffect(() => {
    messageRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);
  const sendMessage = () => {
    if (ws.current.readyState === WebSocket.OPEN) {
      ws.current.send(
        JSON.stringify({
          receiver_id: Number(id),
          content: msg,
        }),
      );
    }
    setmsg("");
  };
  return (
    <>
      <header className="flex items-center gap-3 px-4 py-2 dark:bg-gray-800">
        <Link to={"/"} className="md:hidden">
          <ArrowLeft />
        </Link>

        <div>
          <span className="grid size-11 place-items-center rounded-full bg-gray-200 font-semibold text-gray-600">
            {contact?.username?.[0]?.toUpperCase() || "?"}
          </span>
          <div className="flex-1">
            <strong>{contact?.username || "loading..."}</strong>
            <p>Online</p>
          </div>
        </div>
        <button title="delete chat" className="text-gray-500">
          <Trash2 size={20} />
        </button>
      </header>
      <div className="flex flex-1 flex-col gap-2 overflow-y-auto bg-stone-200 p-4 md:px-12 dark:bg-gray-950">
        {messages?.map((m) => (
          <div
            className={`max-w-[75%] rounded-xl px-3 py-1.5 shadow-sm ${m.sender_id == user.ID ? "self-end rounded-tr-none bg-emerald-100 dark:bg-emerald-900" : "self-start rounded-tl-none bg-white dark:bg-gray-800"}`}
            key={m.id}
          >
            {m.content}
          </div>
        ))}
        <div ref={messageRef} />
      </div>
      <div className="flex items-center gap-2 p-2 ">
        <input
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              sendMessage();
            }
          }}
          value={msg}
          onChange={(e) => setmsg(e.target.value)}
          className="w-full border-gray-200 bg-white px-4 py-2.5 outline-emerald-700 dark:border-gray-700 dark:bg-gray-900 min-w-0 rounded-full"
          type="text"
          placeholder="Type a message"
        />
        <button onClick={sendMessage}>
          <SendHorizontal size={20} />
        </button>
      </div>
    </>
  );
}

export default ChatPage;
