import AppRoutes from "./routes/AppRoutes";
import DevAccountSwitcher from "./components/dev/DevAccountSwitcher";

export default function App() {
  return (
    <>
      <AppRoutes />
      <DevAccountSwitcher />
    </>
  );
}
