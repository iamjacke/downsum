import { useAuth } from "@/contexts/AuthContext";
import { Button } from "@/components/ui/button";
import { LogIn } from "lucide-react";

interface LoginBannerProps {
  message?: string;
  compact?: boolean;
}

export function LoginBanner({
  message = "Sign in to save subtitles and create summaries",
  compact = false,
}: LoginBannerProps) {
  const { login, authState } = useAuth();

  if (authState !== "unauthenticated") {
    return null;
  }

  if (compact) {
    return (
      <Button variant="outline" size="sm" onClick={login} className="gap-2">
        <LogIn className="h-4 w-4" />
        Sign in
      </Button>
    );
  }

  return (
    <div className="flex items-center justify-between p-3 bg-muted/50 rounded-lg border">
      <span className="text-sm text-muted-foreground">{message}</span>
      <Button variant="default" size="sm" onClick={login} className="gap-2">
        <LogIn className="h-4 w-4" />
        Sign in with Google
      </Button>
    </div>
  );
}
