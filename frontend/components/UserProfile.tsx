import { useAuth } from "@/contexts/AuthContext";
import { useApiHost } from "@/hooks/use-api-host";
import { useTheme, type ThemeName, type ColorMode } from "./theme-provider";
import { formatDate, getRelativeTime, getInitials } from "@/lib/utils";
import { Avatar, AvatarFallback, AvatarImage } from "./ui/avatar";
import { Badge } from "./ui/badge";
import { Card, CardContent } from "./ui/card";
import { Skeleton } from "./ui/skeleton";
import { Button } from "./ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "./ui/select";
import { LogOut, Moon, Sun, Monitor } from "lucide-react";
import { LOCAL_URL, PRODUCTION_URL } from "@/constants";
import { LoginBanner } from "./LoginBanner";
import { YouTubeSection } from "./YouTubeSection";
import { useThemeSync } from "@/hooks/use-theme-sync";

const THEME_OPTIONS: { value: ThemeName; label: string; colors: [string, string, string] }[] = [
  { value: "default", label: "Default", colors: ["#1e293b", "#e2e8f0", "#f8fafc"] },
  { value: "minimal", label: "Minimal", colors: ["#3b3b44", "#e5e5e8", "#fcfcfd"] },
  { value: "warm", label: "Warm", colors: ["#3d3530", "#e8dfd6", "#f7f2ed"] },
];

const COLOR_MODE_OPTIONS: { value: ColorMode; icon: typeof Sun; label: string }[] = [
  { value: "light", icon: Sun, label: "Light" },
  { value: "dark", icon: Moon, label: "Dark" },
  { value: "system", icon: Monitor, label: "System" },
];

export function UserProfile() {
  const { authState, user, logout, isLoggingOut } = useAuth();
  const { apiHost, setApiHost } = useApiHost();
  const { theme, colorMode, setTheme, setColorMode } = useTheme();

  useThemeSync();

  const handleLogout = async () => {
    try {
      await logout();
    } catch (err) {
      console.error("Logout failed:", err);
    }
  };

  // Loading state
  if (authState === "loading") {
    return (
      <div className="space-y-6 p-6">
        <div className="flex items-center gap-4">
          <Skeleton className="h-16 w-16 rounded-full" />
          <div className="space-y-2 flex-1">
            <Skeleton className="h-5 w-32" />
            <Skeleton className="h-4 w-48" />
          </div>
        </div>
        <Skeleton className="h-24 w-full" />
        <Skeleton className="h-32 w-full" />
      </div>
    );
  }

  const ThemeSettings = () => (
    <div>
      <h3 className="text-sm font-semibold mb-3">Appearance</h3>
      <div className="space-y-4">
        {/* Theme selector */}
        <div className="space-y-2">
          <span className="text-xs text-muted-foreground">Theme</span>
          <div className="grid grid-cols-3 gap-2">
            {THEME_OPTIONS.map((opt) => (
              <button
                key={opt.value}
                onClick={() => setTheme(opt.value)}
                className={`flex flex-col items-center gap-1.5 rounded-md border p-2.5 text-xs transition-colors ${
                  theme === opt.value
                    ? "border-primary bg-accent"
                    : "border-border hover:border-muted-foreground/30"
                }`}
              >
                <div className="flex gap-0.5">
                  {opt.colors.map((c, i) => (
                    <div
                      key={i}
                      className="h-4 w-4 rounded-sm border border-border/50"
                      style={{ backgroundColor: c }}
                    />
                  ))}
                </div>
                <span>{opt.label}</span>
              </button>
            ))}
          </div>
        </div>

        {/* Color mode */}
        <div className="space-y-2">
          <span className="text-xs text-muted-foreground">Color mode</span>
          <div className="flex rounded-md border border-border overflow-hidden">
            {COLOR_MODE_OPTIONS.map((opt) => {
              const Icon = opt.icon;
              return (
                <button
                  key={opt.value}
                  onClick={() => setColorMode(opt.value)}
                  className={`flex-1 flex items-center justify-center gap-1.5 py-1.5 text-xs transition-colors ${
                    colorMode === opt.value
                      ? "bg-accent text-accent-foreground"
                      : "hover:bg-muted text-muted-foreground"
                  }`}
                >
                  <Icon className="h-3.5 w-3.5" />
                  {opt.label}
                </button>
              );
            })}
          </div>
        </div>

        {/* API Host */}
        <div className="flex items-center justify-between">
          <span className="text-sm">API Host</span>
          <Select value={apiHost} onValueChange={setApiHost}>
            <SelectTrigger className="w-32">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={LOCAL_URL}>Local</SelectItem>
              <SelectItem value={PRODUCTION_URL}>Production</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>
    </div>
  );

  // Unauthenticated state - show login banner and settings
  if (authState === "unauthenticated") {
    return (
      <div className="space-y-6 p-6">
        <LoginBanner message="Sign in to view your profile and statistics" />
        <ThemeSettings />
      </div>
    );
  }

  // Authenticated but no user data (shouldn't happen, but handle it)
  if (!user) {
    return null;
  }

  return (
    <div className="space-y-6 p-6">
      <div className="flex items-start gap-4">
        <Avatar className="h-16 w-16">
          <AvatarImage src={user.picture} alt={user.name} />
          <AvatarFallback>{getInitials(user.name)}</AvatarFallback>
        </Avatar>
        <div className="flex-1 min-w-0">
          <h2 className="text-xl font-semibold truncate">{user.name}</h2>
          <p className="text-sm text-muted-foreground truncate">{user.email}</p>
          <div className="flex items-center gap-2 mt-2">
            <Badge variant={user.role === "admin" ? "default" : "secondary"}>
              {user.role}
            </Badge>
            <span className="text-xs text-muted-foreground">
              Member since {formatDate(user.created_at)}
            </span>
          </div>
        </div>
      </div>

      <div>
        <h3 className="text-sm font-semibold mb-3">Statistics</h3>
        <div className="grid grid-cols-2 gap-3">
          <Card>
            <CardContent className="p-4">
              <div className="text-2xl font-bold">
                {user.stats.total_subtitles}
              </div>
              <p className="text-xs text-muted-foreground mt-1">
                Total Subtitles
              </p>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-2xl font-bold">
                {user.stats.total_summaries}
              </div>
              <p className="text-xs text-muted-foreground mt-1">
                Total Summaries
              </p>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-2xl font-bold">
                {user.stats.pending_subtitles}
              </div>
              <p className="text-xs text-muted-foreground mt-1">Pending</p>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-2xl font-bold">
                {user.stats.completed_today}
              </div>
              <p className="text-xs text-muted-foreground mt-1">
                Completed Today
              </p>
            </CardContent>
          </Card>
        </div>
        {user.stats.last_activity_at && (
          <p className="text-xs text-muted-foreground mt-3 text-center">
            Last activity: {getRelativeTime(user.stats.last_activity_at)}
          </p>
        )}
      </div>

      {/* YouTube Section */}
      <YouTubeSection />

      <ThemeSettings />

      <div>
        <Button
          variant="destructive"
          className="w-full"
          onClick={handleLogout}
          disabled={isLoggingOut}
        >
          <LogOut className="h-4 w-4 mr-2" />
          {isLoggingOut ? "Logging out..." : "Logout"}
        </Button>
      </div>
    </div>
  );
}
