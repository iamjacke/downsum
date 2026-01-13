import { useCallback, useEffect, useState } from "react";
import { ContentFormat, SubtitleData } from "@/types";

type UseSubtitleModalsArgs = {
  subtitles: SubtitleData[];
  subtitlesLoaded: boolean;
  fetchSubtitleContent: (videoId: string, format: ContentFormat) => Promise<string>;
};

export const useSubtitleModals = ({
  subtitles,
  subtitlesLoaded,
  fetchSubtitleContent,
}: UseSubtitleModalsArgs) => {
  const [modalSubContent, setModalSubContent] = useState<string | null>(null);
  const [modalFormat, setModalFormat] = useState<ContentFormat | null>(null);
  const [currentVideo, setCurrentVideo] = useState<SubtitleData | null>(null);
  const [isSummaryOpen, setIsSummaryOpen] = useState(false);

  useEffect(() => {
    if (!currentVideo) return;
    const updated = subtitles.find((s) => s.videoId === currentVideo.videoId);
    if (!updated) return;
    const next = {
      ...currentVideo,
      subtitleId: updated.subtitleId ?? currentVideo.subtitleId,
      summaryId: updated.summaryId ?? currentVideo.summaryId,
      summaryStatus: updated.summaryStatus ?? currentVideo.summaryStatus,
      status: updated.status ?? currentVideo.status,
    };
    const changed =
      next.subtitleId !== currentVideo.subtitleId ||
      next.summaryId !== currentVideo.summaryId ||
      next.summaryStatus !== currentVideo.summaryStatus ||
      next.status !== currentVideo.status;
    if (changed) {
      setCurrentVideo(next);
    }
  }, [currentVideo, subtitles]);

  const handleOpenLocation = useCallback(
    (type: "txt" | "srt" | "sum", videoId: string | undefined) => {
      if (!videoId) return;
      window.location.hash = `#sub-${videoId}-${type}`;
    },
    []
  );

  const closeModal = useCallback(() => {
    setModalSubContent(null);
    setModalFormat(null);
    setCurrentVideo(null);
    setIsSummaryOpen(false);
    // Always reset hash when closing modal
    window.location.hash = "";
  }, []);

  const openSubModal = useCallback(
    (video: SubtitleData, format: ContentFormat) => {
      // Перед открытием нового окна всегда сначала сбрасываем hash, затем выставляем нужный
      window.location.hash = "";
      // If another modal is open, close it first, then open the new one after state reset
      if (isSummaryOpen || modalSubContent) {
        closeModal();
        setTimeout(() => {
          window.location.hash = `#sub-${video.videoId}-${format}`;
          if (!subtitlesLoaded) return;
          fetchSubtitleContent(video.videoId, format).then((text) => {
            setModalSubContent(text);
            setModalFormat(format);
            setCurrentVideo(video);
            setIsSummaryOpen(false);
            // handleOpenLocation(format, video.videoId); // hash уже установлен выше
          });
        }, 0);
      } else {
        window.location.hash = `#sub-${video.videoId}-${format}`;
        if (!subtitlesLoaded) return;
        fetchSubtitleContent(video.videoId, format).then((text) => {
          setModalSubContent(text);
          setModalFormat(format);
          setCurrentVideo(video);
          setIsSummaryOpen(false);
          // handleOpenLocation(format, video.videoId); // hash уже установлен выше
        });
      }
    },
    [
      closeModal,
      fetchSubtitleContent,
      modalSubContent,
      isSummaryOpen,
      subtitlesLoaded,
    ]
  );

  const openSumModal = useCallback(
    (video: SubtitleData) => {
      // Перед открытием нового окна всегда сначала сбрасываем hash, затем выставляем нужный
      window.location.hash = "";
      const openSummary = () => {
        window.location.hash = `#sub-${video.videoId}-sum`;
        if (!subtitlesLoaded) return;
        setModalSubContent(null);
        setModalFormat("sum");
        setCurrentVideo(video);
        setIsSummaryOpen(true);
      };
      if (isSummaryOpen || modalSubContent) {
        closeModal();
        setTimeout(() => {
          openSummary();
        }, 0);
      } else {
        openSummary();
      }
    },
    [
      closeModal,
      modalSubContent,
      isSummaryOpen,
      subtitlesLoaded,
    ]
  );

  // Handle location.hash after subtitles are loaded
  useEffect(() => {
    if (!subtitlesLoaded) return;
    // Only process hash if not loading and subtitles exist
    const hash = window.location.hash;
    // Example hash: #sub-VIDEOID-txt, #sub-VIDEOID-srt, #sub-VIDEOID-sum
    const match = hash.match(/^#sub-([a-zA-Z0-9_-]{11,})-(txt|srt|sum)$/);
    if (match) {
      const videoId = match[1];
      const type = match[2] as ContentFormat | "sum";
      const video = subtitles.find((s) => s.videoId === videoId);
      if (!video) return;
      if (type === "sum") {
        // Only open if not already open or for different video
        if (!(isSummaryOpen && currentVideo?.videoId === videoId)) {
          openSumModal(video);
        }
      } else if (type === "txt" || type === "srt") {
        if (
          !(
            modalSubContent &&
            currentVideo?.videoId === videoId &&
            modalFormat === type
          )
        ) {
          openSubModal(video, type);
        }
      }
    }
    // If hash doesn't match, close modal
    else if ((isSummaryOpen || modalSubContent) && !hash) {
      closeModal();
    }
    // eslint-disable-next-line
  }, [subtitlesLoaded, subtitles, openSubModal, openSumModal]);

  return {
    modalSubContent,
    modalFormat,
    currentVideo,
    isSummaryOpen,
    openSubModal,
    openSumModal,
    closeModal,
    handleOpenLocation,
  };
};
