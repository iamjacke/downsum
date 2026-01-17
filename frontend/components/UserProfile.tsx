import { useAuth } from "@/contexts/AuthContext";
import { useApiHost } from "@/hooks/use-api-host";
import { toggleTheme, getTheme } from "./theme-provider";
import { formatDate, getRelativeTime, getInitials } from "@/lib/utils";
import { Avatar, AvatarFallback, AvatarImage } from "./ui/avatar";
import { Badge } from "./ui/badge";
import { Card, CardContent } from "./ui/card";
import { Skeleton } from "./ui/skeleton";
import { Button } from "./ui/button";
import { Switch } from "./ui/switch";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "./ui/select";
import { LogOut, Moon, Sun } from "lucide-react";
import { LOCAL_URL, PRODUCTION_URL } from "@/constants";
import { useState } from "react";
import { LoginBanner } from "./LoginBanner";
import { YouTubeSection } from "./YouTubeSection";

export function UserProfile() {
  const { authState, user, logout, isLoggingOut } = useAuth();
  const { apiHost, setApiHost } = useApiHost();
  const [isDark, setIsDark] = useState(getTheme() === "dark");

  const handleThemeToggle = () => {
    toggleTheme();
    setIsDark(getTheme() === "dark");
  };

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

  // Unauthenticated state - show login banner and settings
  if (authState === "unauthenticated") {
    return (
      <div className="space-y-6 p-6">
        <LoginBanner message="Sign in to view your profile and statistics" />

        <div>
          <h3 className="text-sm font-semibold mb-3">Settings</h3>
          <div className="space-y-3">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                {isDark ? (
                  <Moon className="h-4 w-4" />
                ) : (
                  <Sun className="h-4 w-4" />
                )}
                <span className="text-sm">Dark Mode</span>
              </div>
              <Switch checked={isDark} onCheckedChange={handleThemeToggle} />
            </div>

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

      <div>
        <h3 className="text-sm font-semibold mb-3">Settings</h3>
        <div className="space-y-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              {isDark ? (
                <Moon className="h-4 w-4" />
              ) : (
                <Sun className="h-4 w-4" />
              )}
              <span className="text-sm">Dark Mode</span>
            </div>
            <Switch checked={isDark} onCheckedChange={handleThemeToggle} />
          </div>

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
