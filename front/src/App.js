import { Routes, Route, Outlet, useLocation, Navigate } from "react-router-dom";
import SignupPage from "./pages/SignupPage";
import LoginPage from "./pages/LoginPage";
import axios from "axios";
import Sidebar from "./Components/Sidebar";
import HomePage from "./pages/HomePage";
import { useAuth } from "./context/AuthContext";
import ChatPage from "./pages/ChatPage";

axios.defaults.withCredentials = true;

function Layout() {
  const open = useLocation().pathname !== "/"; // on phones, show the page instead of the list

  return (
    <div className="flex h-dvh flex-col bg-white text-gray-900 md:flex-row dark:bg-gray-900 dark:text-gray-100">
      <Sidebar open={open} />
      <main
        className={`${open ? "flex" : "hidden md:flex"} min-h-0 min-w-0 flex-1 flex-col bg-gray-100 dark:bg-gray-950`}
      >
        <Outlet />
      </main>
    </div>
  );
}
function App() {
  const { user, loading } = useAuth();

  if (loading) {
    return <div>Loading...</div>;
  }

  return (
    <Routes>
      <Route
        path="/login"
        element={user ? <Navigate to={"/"} /> : <LoginPage />}
      />
      <Route
        path="/signup"
        element={user ? <Navigate to={"/"} /> : <SignupPage />}
      />
      <Route element={user ? <Layout /> : <Navigate to={"/login"} />}>
        <Route path="/" element={<HomePage />} />
        <Route path="/chat/:id" element={<ChatPage />} />
        <Route path="*" element={<HomePage />} />
      </Route>
    </Routes>
  );
}

export default App;
