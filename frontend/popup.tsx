import {
  CalendarDays,
  Clipboard,
  ChevronDown,
  ChevronUp,
  Loader2,
  Text,
  X,
} from "lucide-react";
import { useEffect, useRef, useState, useTransition } from "react";
import { Button } from "./components/ui/button";
import { Input } from "./components/ui/input";
import { SubtitleCard } from "./components/SubtitleCard";
import { SubtitleModal } from "./components/SubtitleModal";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "./components/ui/dropdown";
import { DropdownMenuSeparator } from "@radix-ui/react-dropdown-menu";
import { API_HOST, INITIAL_DATE } from "@/constants";
import { cn, extractYouTubeVideoId } from "@/lib/utils";

type SubtitleFormat = "txt" | "srt";

type SubtitleData = {
  videoId: string;
  title?: string;
  url: string;
  createdAt?: string;
};

export const Popup = () => {
  const [search, setSearch] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [subtitles, setSubtitles] = useState<SubtitleData[]>([]);
  const [modalContent, setModalContent] = useState<string | null>(null);
  const [modalFormat, setModalFormat] = useState<SubtitleFormat | null>(null);
  const [currentVideo, setCurrentVideo] = useState<SubtitleData | null>(null);
  const [sortMode, setSortMode] = useState<"date" | "alpha">("date");
  const [sortDirection, setSortDirection] = useState<"asc" | "desc">("desc");
  const inputRef = useRef<HTMLInputElement>(null);
  const [isPending, startTransition] = useTransition();

  const isValidYoutubeURL = (value: string) =>
    /(?:https?:\/\/)?(?:www\.)?(?:youtube\.com\/(?:watch\?(.*&)?v=|v\/|embed\/|shorts\/|live\/)|youtu\.be\/)([a-zA-Z0-9_-]{11})/.test(
      value
    );

  useEffect(() => {
    inputRef.current?.focus();
    fetch(`${API_HOST}/api/v1/list`)
      .then((res) => res.json())
      .then((data: SubtitleData[]) => {
        setSubtitles(data);
      });
  }, []);

  const handlePaste = async () => {
    try {
      const text = await navigator.clipboard.readText();
      setSearch(text);
    } catch (err) {
      console.error("Clipboard error", err);
    }
  };

  const handleSubmit = async () => {
    if (!isValidYoutubeURL(search)) return;
    const videoId = extractYouTubeVideoId(search);
    if (!videoId || subtitles.find((s) => s.videoId === videoId)) return;

    setIsLoading(true);
    const res = await fetch(
      `${API_HOST}/api/v1/fetch/${encodeURIComponent(search)}`
    );
    const data = await res.json();
    if (res.ok) {
      setSubtitles((prev) => [data, ...prev]);
    }
    setIsLoading(false);
    setSearch("");
  };

  const handleDelete = (id: string) => {
    fetch(`${API_HOST}/api/v1/delete/${id}`, { method: "DELETE" }).then(() =>
      setSubtitles((prev) => prev.filter((v) => v.videoId !== id))
    );
  };

  const openModal = (video: SubtitleData, format: SubtitleFormat) => {
    fetch(`${API_HOST}/api/v1/view/${video.videoId}/${format}`)
      .then((res) => res.text())
      .then((text) => {
        setModalContent(text);
        setModalFormat(format);
        setCurrentVideo(video);
      });
  };

  const closeModal = () => {
    setModalContent(null);
    setModalFormat(null);
    setCurrentVideo(null);
  };

  const filtered = subtitles.filter((s) => {
    const videoIdMatch = s.videoId?.includes(search);
    const urlMatch = s.url?.includes(search);
    const titleMatch = s.title?.toLowerCase().includes(search.toLowerCase());
    const searchVideoId = extractYouTubeVideoId(search);
    const extractedMatch = searchVideoId && s.videoId?.includes(searchVideoId);
    return videoIdMatch || urlMatch || titleMatch || extractedMatch;
  });

  const sorted = [...filtered].sort((a, b) => {
    const factor = sortDirection === "asc" ? 1 : -1;
    console.log("sorder", sortDirection);
    if (sortMode === "alpha") {
      return factor * (a.title || "").localeCompare(b.title || "");
    } else {
      const aTime = new Date(a.createdAt || INITIAL_DATE).getTime();
      const bTime = new Date(b.createdAt || INITIAL_DATE).getTime();
      return factor * (aTime - bTime);
    }
  });

  return (
    <div className="relative w-[380px] h-[480px] bg-background text-foreground border border-muted rounded-md overflow-hidden">
      <div className="absolute inset-0 overflow-y-auto">
        <h1 className="text-lg pl-4 mt-3 font-medium">YouTube Subtitles</h1>
        <div className="sticky top-0 z-20 bg-background px-4 pt-4 pb-3 space-y-2">
          <div className="relative flex items-center gap-2">
            <Input
              ref={inputRef}
              placeholder="Вставьте ссылку или ищите"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="flex-1 pr-20 border-border"
            />
            {search.length > 0 ? (
              <button
                onClick={() => setSearch("")}
                className="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
              >
                <X className="w-4 h-4" />
              </button>
            ) : (
              <Button
                variant="ghost"
                size="icon"
                onClick={handlePaste}
                className="absolute right-0 top-1/2 -translate-y-1/2"
              >
                <Clipboard className="h-4 w-4" />
              </Button>
            )}
          </div>

          {isValidYoutubeURL(search) &&
            !subtitles.some(
              (s) => s.videoId === extractYouTubeVideoId(search)
            ) && (
              <Button
                onClick={handleSubmit}
                disabled={isLoading}
                className="w-full"
              >
                {isLoading ? (
                  <Loader2 className="w-4 h-4 animate-spin" />
                ) : (
                  "Скачать"
                )}
              </Button>
            )}
        </div>

        <div className="px-4 pb-4 space-y-3">
          <div className="flex justify-between items-center text-sm text-muted-foreground">
            <span>Найдено: {sorted.length}</span>
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  className="hover:bg-transparent ring-0 ring-offset-0 focus:outline-none focus:ring-0 focus:ring-offset-0"
                >
                  {sortMode === "date" ? (
                    sortDirection === "asc" ? (
                      <CalendarDays className="w-4 h-4 text-primary rotate-180 transition-transform" />
                    ) : (
                      <CalendarDays className="w-4 h-4 text-primary transition-transform" />
                    )
                  ) : sortDirection === "asc" ? (
                    <Text className="w-4 h-4 text-primary rotate-180 transition-transform" />
                  ) : (
                    <Text className="w-4 h-4 text-primary transition-transform" />
                  )}
                </Button>
              </DropdownMenuTrigger>

              <DropdownMenuContent className="bg-background border border-border p-1 rounded z-30 shadow-md min-w-[160px] text-sm">
                <DropdownMenuItem
                  onSelect={() => setSortMode("date")}
                  className={cn(
                    "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                    sortMode === "date" && "text-muted-foreground"
                  )}
                >
                  <CalendarDays className="w-4 h-4" /> По дате
                </DropdownMenuItem>
                <DropdownMenuItem
                  onSelect={() => setSortMode("alpha")}
                  className={cn(
                    "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                    sortMode === "alpha" && "text-muted-foreground"
                  )}
                >
                  <Text className="w-4 h-4" /> По алфавиту
                </DropdownMenuItem>
                <DropdownMenuSeparator className="my-1 h-px bg-border" />
                <DropdownMenuItem
                  onSelect={() => setSortDirection("desc")}
                  className={cn(
                    "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                    sortDirection === "desc" && "text-muted-foreground"
                  )}
                >
                  <ChevronDown className="w-4 h-4" /> Сначала новые
                </DropdownMenuItem>
                <DropdownMenuItem
                  onSelect={() => setSortDirection("asc")}
                  className={cn(
                    "flex items-center gap-2 px-2 py-1.5 rounded-md cursor-pointer",
                    sortDirection === "asc" && "text-muted-foreground"
                  )}
                >
                  <ChevronUp className="w-4 h-4" /> Сначала старые
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>

          {sorted.map((video) => (
            <SubtitleCard
              key={video.videoId}
              video={video}
              onOpen={openModal}
              onDelete={handleDelete}
            />
          ))}
        </div>
      </div>

      <SubtitleModal
        open={!!modalContent}
        onClose={closeModal}
        content={modalContent || ""}
        format={modalFormat}
        video={currentVideo}
      />
    </div>
  );
};
