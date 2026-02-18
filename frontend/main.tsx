import React from "react";
import ReactDOM from "react-dom/client";
import { Popup } from "./popup";
import { ThemeProvider } from "./components/theme-provider";
import { AuthProvider } from "./contexts/AuthContext";
import { TooltipProvider } from "@radix-ui/react-tooltip";
import { ErrorBoundary } from "./components/ErrorBoundary";
import "./style.css";

ReactDOM.createRoot(document.getElementById("root")!).render(
  //<React.StrictMode>
  <ErrorBoundary>
    <ThemeProvider>
      <AuthProvider>
        <TooltipProvider delayDuration={200}>
          <Popup />
        </TooltipProvider>
      </AuthProvider>
    </ThemeProvider>
  </ErrorBoundary>
  //</React.StrictMode>
);
