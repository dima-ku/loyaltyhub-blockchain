import { lazy, Suspense, useEffect } from "react";
import {
  createBrowserRouter,
  Outlet,
  RouterProvider,
  ScrollRestoration,
  useLocation,
} from "react-router";
import { RequireRole } from "./auth/RequireRole.tsx";
import { SessionProvider } from "./auth/SessionContext.tsx";
import { Loading } from "./components/States.tsx";

// Each page is its own chunk: the landing does not load the dashboards' chain code.
const LandingRoute = lazy(() =>
  import("./pages/LandingRoute.tsx").then((m) => ({ default: m.LandingRoute })),
);
const Register = lazy(() => import("./pages/Register.tsx").then((m) => ({ default: m.Register })));
const Login = lazy(() => import("./pages/Login.tsx").then((m) => ({ default: m.Login })));
const CustomerDashboard = lazy(() =>
  import("./pages/CustomerDashboard.tsx").then((m) => ({ default: m.CustomerDashboard })),
);
const PartnerDashboard = lazy(() =>
  import("./pages/PartnerDashboard.tsx").then((m) => ({ default: m.PartnerDashboard })),
);
const NotFound = lazy(() => import("./pages/NotFound.tsx").then((m) => ({ default: m.NotFound })));

const TITLES: Record<string, string> = {
  "/": "LoyaltyHub",
  "/register": "Create an account - LoyaltyHub",
  "/login": "Log in - LoyaltyHub",
  "/dashboard": "Dashboard - LoyaltyHub",
  "/business": "Business - LoyaltyHub",
};

function Root() {
  const { pathname } = useLocation();
  useEffect(() => {
    document.title = TITLES[pathname] ?? "Page not found - LoyaltyHub";
  }, [pathname]);

  return (
    <SessionProvider>
      <ScrollRestoration />
      <Suspense
        fallback={
          <div className="wrap">
            <Loading rows={4} label="Loading the page" />
          </div>
        }
      >
        <Outlet />
      </Suspense>
    </SessionProvider>
  );
}

const router = createBrowserRouter([
  {
    element: <Root />,
    children: [
      { path: "/", element: <LandingRoute /> },
      { path: "/register", element: <Register /> },
      { path: "/login", element: <Login /> },
      {
        path: "/dashboard",
        element: (
          <RequireRole allow="client">
            <CustomerDashboard />
          </RequireRole>
        ),
      },
      {
        path: "/business",
        element: (
          <RequireRole allow="partner">
            <PartnerDashboard />
          </RequireRole>
        ),
      },
      { path: "*", element: <NotFound /> },
    ],
  },
]);

export function App() {
  return <RouterProvider router={router} />;
}
