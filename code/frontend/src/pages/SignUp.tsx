import { usePageMeta } from "../seo";
import AuthPage from "../components/AuthPage";

export default function SignUp() {
  usePageMeta("pages.signup.title", "pages.signup.description");
  return <AuthPage page="signup" />;
}
