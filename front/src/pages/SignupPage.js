import React, { useState } from "react";
import { Link } from "react-router-dom";
import { MessagesSquare } from "lucide-react";
import axios from "axios";
function SignupPage() {
  const [Username, SetUsername] = useState("");
  const [Password, SetPassword] = useState("");
  const [Email, SetEmail] = useState("");

  const Signup = async () => {
    try {
      await axios.post("http://localhost:8080/api/signup", {
        Username,
        Email,
        Password,
      });
      window.location.reload();
    } catch (error) {
      console.log(error);
    }
  };

  return (
    <div className="grid bg-green-600/20 min-h-dvh place-items-center p-5">
      <div className="flex w-full max-w-sm flex-col gap-3 rounded-2xl bg-white p-8 text-center text-gray-900 shadow-xl">
        <MessagesSquare size={55} className="mx-auto text-emerald-600" />
        <h1 className="text-3xl font-bold">WhatsApp</h1>
        <p className="text-gray-500">Create your account</p>
        <input
          className="border p-2 rounded-md focus:outline-none"
          type="text"
          placeholder="Email"
          value={Email}
          onChange={(e) => SetEmail(e.target.value)}
        />
        <input
          className="border p-2 rounded-md focus:outline-none"
          type="text"
          placeholder="Username"
          value={Username}
          onChange={(e) => SetUsername(e.target.value)}
        />
        <input
          className="border p-2 rounded-md focus:outline-none"
          type="password"
          placeholder="Password"
          value={Password}
          onChange={(e) => SetPassword(e.target.value)}
        />
        <button
          onClick={() => Signup()}
          className="bg-emerald-700 p-2
        text-white font-semibold rounded-md"
        >
          Signup
        </button>
        <p className="text-sm">
          have an account?
          <Link className="font-semibold text-emerald-700" to={"/login"}>
            Log in
          </Link>
        </p>
      </div>
    </div>
  );
}

export default SignupPage;
