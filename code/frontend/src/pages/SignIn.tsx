import { usePageMeta } from "../seo";
import AuthPage from "../components/AuthPage";

export default function SignIn() {
  usePageMeta("pages.signin.title", "pages.signin.description");
  return <AuthPage page="signin" />;
}
