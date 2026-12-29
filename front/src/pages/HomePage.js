import { MessageSquare } from "lucide-react";
import React from "react";

function HomePage() {
  return (
    <div className="m-auto flex flex-col items-center gap-3 p-6 text-center">
      <MessageSquare size={60} className="text-emerald-700" />
      <h2 className="text-2xl font-semibold">WhatsApp</h2>
      <p className="text-gray-500">Select a chat to start messaging.</p>
    </div>
  );
}

export default HomePage;
