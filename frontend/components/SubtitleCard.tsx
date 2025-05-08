import { useState } from "react";
import { Button } from "./ui/button";
import { Clipboard, FileText, Trash } from "lucide-react";
import { SubtitleData } from "@/types";

type Props = {
  video: SubtitleData;
  onOpen: (video: SubtitleData, format: "txt" | "srt") => void;
  onDelete: (id: string) => void;
};

export const SubtitleCard = ({ video, onOpen, onDelete }: Props) => {
  const [hovered, setHovered] = useState(false);

  return (
    <div
      className="relative border border-border rounded-md p-3 bg-card shadow-sm transition-all hover:shadow-md"
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
    >
      <div className="flex items-start gap-3">
        {video.thumbnail && (
          <a href={video.url} target="_blank" rel="noopener noreferrer">
            <img
              src={video.thumbnail}
              alt="Thumbnail"
              className="w-16 h-10 object-cover rounded"
            />
          </a>
        )}
        <div className="flex-1 min-w-0">
          {video.title ? (
            <a
              href={video.url}
              className="text-sm font-medium hover:underline block truncate"
              target="_blank"
              rel="noopener noreferrer"
            >
              {video.title}
            </a>
          ) : (
            <span className="text-sm text-muted-foreground truncate">
              {video.videoId}
            </span>
          )}
          {video.author && (
            <p className="text-xs text-muted-foreground">
<a
              href={video.authorUrl}
              target="_blank"
              rel="noopener noreferrer"
            >
              {video.author}
            </a></p>
          )}
        </div>

        {hovered && (
          <Button
            onClick={() => onDelete(video.videoId)}
            variant="destructive"
            size="icon"
            className="absolute top-2 right-2 z-10"
            title="Удалить"
          >
            <Trash className="h-4 w-4" />
          </Button>
        )}
      </div>

      <div className="flex gap-2 mt-2">
        <Button
          variant="outline"
          className="flex-1"
          onClick={() => onOpen(video, "txt")}
        >
          <Clipboard className="w-4 h-4 mr-1" />
          TXT
        </Button>
        <Button
          variant="outline"
          className="flex-1"
          onClick={() => onOpen(video, "srt")}
        >
          <FileText className="w-4 h-4 mr-1" />
          SRT
        </Button>
      </div>
    </div>
  );
};
