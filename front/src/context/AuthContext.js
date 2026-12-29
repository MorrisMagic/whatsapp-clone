import axios from "axios";
import { createContext, useContext, useEffect, useState } from "react";

const AuthContext = createContext();

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  async function FetchUser() {
    try {
      const { data } = await axios.get("http://localhost:8080/api/user");
      setUser(data.user);
    } catch (error) {
      console.log(error);
    } finally {
      setLoading(false);
    }
  }

  async function Logout() {
    try {
      await axios.post("http://localhost:8080/api/logout");
      setUser(null);
    } catch (error) {
      console.log(error);
      throw error;
    }
  }

  useEffect(() => {
    FetchUser();
  }, []);

  return (
    <AuthContext.Provider value={{ user, setUser, loading, FetchUser, Logout }}>
      {children}
    </AuthContext.Provider>
  );
}
export function useAuth() {
  return useContext(AuthContext);
}
