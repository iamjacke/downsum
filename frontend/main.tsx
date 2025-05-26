import React from "react";
import ReactDOM from "react-dom/client";
import { Popup } from "./popup";
import { ThemeProvider } from "./components/theme-provider";
import { TooltipProvider } from "@radix-ui/react-tooltip";
import "./style.css";

ReactDOM.createRoot(document.getElementById("root")!).render(
  //<React.StrictMode>
  <ThemeProvider>
    <TooltipProvider delayDuration={200}>
      <Popup />
    </TooltipProvider>
  </ThemeProvider>
  //</React.StrictMode>
);
