import React from "react";
import ReactDOM from "react-dom/client";
import { Popup } from "./popup";
import { ThemeProvider } from "./components/theme-provider";
import "./style.css";

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <ThemeProvider>
      <Popup />
    </ThemeProvider>
  </React.StrictMode>
);
