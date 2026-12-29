import axios from "axios";
import { createContext, useContext, useEffect, useState } from "react";

const ContactContext = createContext();

export default function ContactsProvider({ children }) {
  const [contacts, setContacts] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function FetchContacts() {
      try {
        const { data } = await axios.get("http://localhost:8080/api/contacts");
        setContacts(data.users);
      } catch (error) {
        console.log(error);
      } finally {
        setLoading(false);
      }
    }
    FetchContacts();
  }, []);
  return (
    <ContactContext.Provider value={{ contacts, setContacts, loading }}>
      {children}
    </ContactContext.Provider>
  );
}
export function useContacts() {
  return useContext(ContactContext);
}
