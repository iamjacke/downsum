import { Loader2 } from "lucide-react";
import { cn } from "@/lib/utils";

type LoadingPanelProps = {
  title: string;
  message?: string;
  className?: string;
};

export const LoadingPanel = ({ title, message, className }: LoadingPanelProps) => {
  return (
    <div
      className={cn(
        "flex flex-col items-center justify-center gap-4 py-16 text-sm text-muted-foreground",
        className
      )}
    >
      <div className="flex flex-col items-center gap-3 rounded-2xl border border-border/60 bg-gradient-to-b from-blue-50/60 to-white/60 px-6 py-8 text-center shadow-lg shadow-blue-500/10 backdrop-blur dark:from-slate-900/70 dark:to-slate-800/70">
        <Loader2 className="animate-spin text-primary" size={40} />
        <div className="space-y-1">
          <p className="text-base font-semibold text-foreground">{title}</p>
          {message && (
            <p className="text-xs text-muted-foreground">{message}</p>
          )}
        </div>
      </div>
    </div>
  );
};
