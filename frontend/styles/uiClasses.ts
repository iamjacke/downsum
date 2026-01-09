export const popupUi = {
  container: "flex h-screen w-[100%]",
  inner:
    "relative bg-background text-foreground border border-border rounded-md max-w-sm flex-shrink-0",
  scroll: "inset-0 overflow-y",
  header: "flex items-center justify-between px-4 mt-3",
  headerTitleRow: "flex items-center space-x-2",
  apiButton:
    "px-2 py-1 text-xs text-lg font-medium border border-border rounded",
  headerInfoRow:
    "flex items-center justify-between text-sm text-muted-foreground",
  stickySearch: "sticky top-0 z-20 px-4 pt-4 pb-3 space-y-2 bg-background",
  searchRow: "relative flex items-center gap-2",
  searchInput: "flex-1 pr-20 border-border",
  searchClear:
    "absolute -translate-y-1/2 right-3 top-1/2 text-muted-foreground hover:text-foreground",
  searchPaste: "absolute right-0 -translate-y-1/2 top-1/2",
  downloadButton: "w-full",
  loaderIcon: "w-4 h-4 animate-spin",
  listSection: "px-4 pb-4 space-y-3",
  skeletonCard:
    "w-full h-20 p-4 mb-2 border rounded border-border animate-pulse bg-muted/30",
};

export const subtitleWindowUi = {
  modalContent:
    "relative bg-background text-foreground rounded-md overflow-hidden", // from SubtitleWindow
  modalOverlay: "fixed inset-0 bg-black bg-opacity-50", // from SubtitleWindow
  modalSize: "max-w-4xl w-full max-h-[90vh] overflow-auto", // from SubtitleWindow
  closeButton: "text-muted-foreground hover:text-foreground mt-1", // from SubtitleWindow
  header: "flex items-center justify-between px-6 py-3",
  headerMobileFixed: `
  flex items-center justify-between px-4 py-3 border-b border-muted
  fixed top-0 left-0 w-full z-10 bg-background
`,
  mobileContentScroll: "overflow-y-auto px-2 pb-4 h-full",
  title: "text-lg font-semibold", // from SubtitleWindow
  formatBadge: "ml-2 px-2 py-0.5 rounded bg-muted text-xs font-medium", // from SubtitleWindow
  copyButton:
    "h-8 w-8 border border-muted rounded hover:bg-muted/20", // from SubtitleWindow
  sumContent: "p-6 text-sm whitespace-pre-wrap", // from SubtitleWindow
  srtContent: "p-6 text-sm whitespace-pre-wrap font-mono", // from SubtitleWindow
  txtContent:
    "p-6 text-[15px] leading-7 tracking-[0.01em] text-foreground/90 font-serif", // from SubtitleWindow
  fallbackPre:
    "p-6 text-sm whitespace-pre-wrap font-mono text-muted-foreground", // from SubtitleWindow
  drawerAside: `
  bg-background border-border border-r border-muted overflow-auto
  transition-all duration-200
  fixed top-0 right-0 h-full
  [width:calc(100vw)] 
  max-w-[calc(100vw)]
  min-w-[200px]
  z-40
  desktop:[position:fixed]
  mobile:[width:380px] mobile:max-w-full
  mobile:left-1/2 mobile:top-1/2 mobile:-translate-x-1/2 mobile:-translate-y-1/2 mobile:rounded-md mobile:shadow-2xl
`,
  stickyHeader: "sticky top-0 z-20 bg-background border-b border-muted",
  srtEntryBase: "p-2 mb-1 border rounded shadow-sm border-border bg-muted/40", // from SubtitleWindow
  srtEntryActive: "bg-yellow-100 dark:bg-yellow-900 border-yellow-400", // from SubtitleWindow
  srtIndex: "font-mono text-xs text-muted-foreground", // from SubtitleWindow
  srtTime:
    "text-xs font-mono px-2 py-0.5 rounded bg-zinc-200 dark:bg-zinc-800 text-blue-700 dark:text-blue-200 transition-colors hover:bg-blue-200 dark:hover:bg-blue-700", // from SubtitleWindow
  srtTimeActive: "ring-2 ring-blue-400", // from SubtitleWindow
  keywordSpan:
    "inline-block px-2 py-0.5 mr-1 rounded font-semibold text-xs align-middle", // from SubtitleWindow
};

export const subtitleModalUi = {
  overlay:
    "fixed inset-0 bg-black bg-opacity-60 z-50 flex items-center justify-center",
  content:
    "bg-background text-foreground rounded-lg shadow-lg max-w-3xl w-full max-h-[80vh] overflow-auto relative",
  header: "flex items-center justify-between px-6 py-4 border-b border-muted",
  title: "text-xl font-semibold",
  formatBadge: "ml-3 px-2 py-0.5 rounded bg-muted text-xs font-medium",
  closeButton:
    "absolute top-4 right-4 text-muted-foreground hover:text-foreground",
  textarea:
    "w-full min-h-[200px] p-4 border border-muted rounded resize-none bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-blue-500",
  textareaMobile:
    "w-full min-h-[150px] p-3 border border-muted rounded resize-none bg-background text-foreground focus:outline-none focus:ring-2 focus:ring-blue-500",
  textareaDesktop:
    "text-sm whitespace-pre-wrap overflow-y-auto mb-4 w-full bg-white dark:bg-zinc-900 border border-input rounded p-2 resize-none focus:outline focus:outline-ring focus:outline-2 grow h-[78vh] min-h-[200px]",
  txtContent:
    "text-[15px] leading-7 tracking-[0.01em] text-foreground/90 font-serif whitespace-pre-wrap overflow-y-auto mb-4 w-full bg-white dark:bg-zinc-900 border border-input rounded p-4 max-h-[78vh]",
  markdown: "prose max-w-none p-4 overflow-auto",
  selectAllButton:
    "mr-2 px-3 py-1 text-sm font-medium border border-muted rounded hover:bg-muted/20",
  copyButton:
    "px-3 py-1 text-sm font-medium border border-muted rounded hover:bg-muted/20",
  mobileToast:
    "fixed bottom-4 left-1/2 transform -translate-x-1/2 bg-blue-600 text-white px-4 py-2 rounded shadow-lg",
  contentBase:
    "fixed z-50 top-1/2 left-1/2 overflow-y-auto -translate-x-1/2 -translate-y-1/2 bg-white dark:bg-zinc-900 rounded-lg shadow-lg p-4 border border-border w-full h-full",
  contentMobile: "w-[99vw] max-w-[99vw] max-h-[95dvh] p-2 rounded-md",
  contentExtensionPopup: "w-[95vw] max-w-[480px] max-h-[85vh] p-4 rounded-lg",
  contentDefault: "w-[95vw] max-w-4xl max-h-[95vh] p-4 rounded-lg",
};
