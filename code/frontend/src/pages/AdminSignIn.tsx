import { useContent } from "../editable";
import Logo from "../components/Logo";
import SignInPage from "../components/admin/SignInPage";

/** The door to the management area: the mock session, signed in as an admin. */
export default function AdminSignIn() {
  const title = useContent<string>("admin.signInTitle");
  const text = useContent<string>("admin.signInText");
  return <SignInPage title={title} description={text} to="/admin" roles={[["admin", "Admin"]]} brand={<Logo />} />;
}
