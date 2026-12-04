import "@fontsource/overpass/600.css";
import "@fontsource/overpass/800.css";
import "@fontsource/public-sans/400.css";
import "@fontsource/public-sans/600.css";
import "@fontsource/overpass-mono/500.css";
import "./theme/global.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

const root = document.getElementById("root");
if (!root) throw new Error("No #root element");

// Mode "static" (npm run build:static) is the public landing: no API, no chain code. The constant
// condition lets the bundler drop the other branch and everything only it imports.
if (import.meta.env.MODE === "static") {
  import("./pages/StaticLanding.tsx").then(({ StaticLanding }) => {
    createRoot(root).render(
      <StrictMode>
        <StaticLanding />
      </StrictMode>,
    );
  });
} else {
  import("./App.tsx").then(({ App }) => {
    createRoot(root).render(
      <StrictMode>
        <App />
      </StrictMode>,
    );
  });
}
