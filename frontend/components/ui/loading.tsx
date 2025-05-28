import { Loader2 } from "lucide-react";

export const LoadingPlaceholder = () => (
  <div className="px-4 pb-4 space-y-4 animate-pulse">
    <div className="flex flex-col items-center justify-center py-6 text-center text-muted-foreground">
      <Loader2 className="w-6 h-6 mb-3 animate-spin" />
      <p className="text-sm">Connecting to server...</p>
    </div>

    <div className="space-y-3">
      <div className="w-3/4 h-8 mx-auto rounded bg-muted/40" />
      <div className="w-2/3 h-6 mx-auto rounded bg-muted/30" />
    </div>
    <div className="space-y-2">
      <div className="w-1/3 h-6 rounded bg-muted/30" />
      <div className="w-1/4 h-6 rounded bg-muted/30" />
    </div>

    <div className="w-full h-24 rounded bg-muted/50" />
  </div>
);