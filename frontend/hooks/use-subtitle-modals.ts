import { useCallback, useEffect, useState } from "react";
import { ContentFormat, SubtitleData } from "@/types";

type UseSubtitleModalsArgs = {
  subtitles: SubtitleData[];
  subtitlesLoaded: boolean;
  fetchSubtitleContent: (videoId: string, format: ContentFormat) => Promise<string>;
  fetchSummaryContent: (summaryId: number) => Promise<string>;
  fetchLegacySummaryContent: (videoId: string) => Promise<string>;
};

export const useSubtitleModals = ({
  subtitles,
  subtitlesLoaded,
  fetchSubtitleContent,
  fetchSummaryContent,
  fetchLegacySummaryContent,
}: UseSubtitleModalsArgs) => {
  const [modalSubContent, setModalSubContent] = useState<string | null>(null);
  const [modalSumContent, setModalSumContent] = useState<string | null>(null);
  const [modalFormat, setModalFormat] = useState<ContentFormat | null>(null);
  const [currentVideo, setCurrentVideo] = useState<SubtitleData | null>(null);

  const handleOpenLocation = useCallback(
    (type: "txt" | "srt" | "sum", videoId: string | undefined) => {
      if (!videoId) return;
      window.location.hash = `#sub-${videoId}-${type}`;
    },
    []
  );

  const closeModal = useCallback(() => {
    setModalSumContent(null);
    setModalSubContent(null);
    setModalFormat(null);
    setCurrentVideo(null);
    // Always reset hash when closing modal
    window.location.hash = "";
  }, []);

  const openSubModal = useCallback(
    (video: SubtitleData, format: ContentFormat) => {
      // Перед открытием нового окна всегда сначала сбрасываем hash, затем выставляем нужный
      window.location.hash = "";
      // If another modal is open, close it first, then open the new one after state reset
      if (modalSumContent || modalSubContent) {
        closeModal();
        setTimeout(() => {
          window.location.hash = `#sub-${video.videoId}-${format}`;
          if (!subtitlesLoaded) return;
          fetchSubtitleContent(video.videoId, format).then((text) => {
            setModalSubContent(text);
            setModalFormat(format);
            setCurrentVideo(video);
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
          // handleOpenLocation(format, video.videoId); // hash уже установлен выше
        });
      }
    },
    [
      closeModal,
      fetchSubtitleContent,
      modalSubContent,
      modalSumContent,
      subtitlesLoaded,
    ]
  );

  const openSumModal = useCallback(
    (video: SubtitleData) => {
      // Перед открытием нового окна всегда сначала сбрасываем hash, затем выставляем нужный
      window.location.hash = "";
      const loadSummary = async () => {
        if (video.summaryId) {
          return fetchSummaryContent(video.summaryId);
        }
        return fetchLegacySummaryContent(video.videoId);
      };
      if (modalSumContent || modalSubContent) {
        closeModal();
        setTimeout(() => {
          window.location.hash = `#sub-${video.videoId}-sum`;
          if (!subtitlesLoaded) return;
          loadSummary().then((text) => {
            setModalSumContent(text);
            setModalFormat("sum");
            setCurrentVideo(video);
            // handleOpenLocation("sum", video.videoId); // hash уже установлен выше
          });
        }, 0);
      } else {
        window.location.hash = `#sub-${video.videoId}-sum`;
        if (!subtitlesLoaded) return;
        loadSummary().then((text) => {
          setModalSumContent(text);
          setModalFormat("sum");
          setCurrentVideo(video);
          // handleOpenLocation("sum", video.videoId); // hash уже установлен выше
        });
      }
    },
    [
      closeModal,
      fetchLegacySummaryContent,
      fetchSummaryContent,
      modalSubContent,
      modalSumContent,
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
        if (!(modalSumContent && currentVideo?.videoId === videoId)) {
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
    else if ((modalSumContent || modalSubContent) && !hash) {
      closeModal();
    }
    // eslint-disable-next-line
  }, [subtitlesLoaded, subtitles, openSubModal, openSumModal]);

  return {
    modalSubContent,
    modalSumContent,
    modalFormat,
    currentVideo,
    openSubModal,
    openSumModal,
    closeModal,
    handleOpenLocation,
  };
};
