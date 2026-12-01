/* eslint-disable react-refresh/only-export-components */
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import App from "./App.tsx";
import "./index.css";

const Root = () => {
  if (process.env.NODE_ENV === "development") {
    return <App />;
  } else {
    return (
      <StrictMode>
        <App />
      </StrictMode>
    );
  }
};

// Test 10
createRoot(document.getElementById("root")!).render(<Root />);
