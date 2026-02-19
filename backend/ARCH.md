# DownSum Dependency Architecture Diagram

Below is a detailed dependency diagram between the main directories and layers of the project. Arrows indicate the direction of usage (import/use/call). All key layers are included: entry points, services, repositories, models, utilities, middleware, storage, worker, summarizer, pkg, and others.

```mermaid
flowchart TD
  subgraph EntryPoints
    CMD_MAIN["cmd/server/main.go"]
    CMD_SETUP["cmd/server/setup.go"]
  end

  subgraph Config
    CONFIG["config (YAML, Go struct)"]
  end

  subgraph Internal
    IHANDLER["internal/handler/*"]
    ISERVICE["internal/service/*"]
    IREPO["internal/repository/*"]
    IMODEL["internal/model/*"]
    ISTORAGE["internal/storage/*"]
    IYOUTUBE["internal/youtube/youtube.go"]
    IMIDDLEWARE["internal/middleware/*"]
    ILOGGER["internal/logger/logger.go"]
    IERRORS["internal/errors/errors.go"]
    IUTILS["internal/utils/*"]
    ICONST["internal/constants/constants.go"]
    IMETRICS["internal/metrics/metrics.go"]
    IPROMPTS["internal/prompts/*"]
    ITRANSLATOR["internal/translator/translator.go"]
    IWORKER["internal/worker/*"]
    IAPP["internal/app/*"]
    IINTERFACES["internal/interfaces/interfaces.go"]
  end

  subgraph PKG
    PKGUTILS["pkg/utils/*"]
    PKGMODELS["pkg/models/*"]
  end

  subgraph SVC
    SVC_SERVICE["svc/service.go"]
  end

  subgraph Summarizer
    SUMMARIZER["summarizer/summarizer.go"]
    ISUMMARIZER["internal/summarizer/summarizer.go"]
  end

  CMD_MAIN -->|calls| CMD_SETUP
  CMD_MAIN -->|uses| IHANDLER
  CMD_MAIN -->|uses| ISERVICE
  CMD_MAIN -->|uses| IREPO
  CMD_MAIN -->|uses| ISTORAGE
  CMD_MAIN -->|uses| IMIDDLEWARE
  CMD_MAIN -->|uses| ILOGGER
  CMD_MAIN -->|uses| IERRORS
  CMD_MAIN -->|uses| CONFIG
  CMD_MAIN -->|uses| SUMMARIZER
  CMD_MAIN -->|uses| IWORKER

  CMD_SETUP -->|uses| ISERVICE
  CMD_SETUP -->|uses| ISTORAGE
  CMD_SETUP -->|uses| IREPO
  CMD_SETUP -->|uses| IMODEL
  CMD_SETUP -->|uses| CONFIG

  IHANDLER --> ISERVICE
  IHANDLER --> IMODEL
  IHANDLER --> IREPO
  IHANDLER --> IMIDDLEWARE
  IHANDLER --> ILOGGER
  IHANDLER --> IERRORS

  ISERVICE --> IREPO
  ISERVICE --> IMODEL
  ISERVICE --> ISTORAGE
  ISERVICE --> IYOUTUBE
  ISERVICE --> IUTILS
  ISERVICE --> ILOGGER
  ISERVICE --> IERRORS
  ISERVICE --> IPROMPTS
  ISERVICE --> IMETRICS
  ISERVICE --> ITRANSLATOR
  ISERVICE --> IINTERFACES

  IREPO --> IMODEL
  IREPO --> ISTORAGE
  IREPO --> IERRORS

  ISTORAGE --> IUTILS
  ISTORAGE --> ILOGGER
  ISTORAGE --> IERRORS

  IYOUTUBE --> IUTILS
  IYOUTUBE --> IERRORS

  IMIDDLEWARE --> ILOGGER
  IMIDDLEWARE --> IERRORS
  IMIDDLEWARE --> IMODEL

  IWORKER --> ISERVICE
  IWORKER --> ISTORAGE
  IWORKER --> ILOGGER
  IWORKER --> IMODEL

  SUMMARIZER --> ISERVICE
  SUMMARIZER --> ISTORAGE
  SUMMARIZER --> ILOGGER
  SUMMARIZER --> CONFIG

  ISUMMARIZER --> ISERVICE
  ISUMMARIZER --> ISTORAGE
  ISUMMARIZER --> ILOGGER

  PKGUTILS --> IUTILS
  PKGMODELS --> IMODEL

  SVC_SERVICE --> ISERVICE
  SVC_SERVICE --> IMODEL

  IPROMPTS --> IMODEL
  IPROMPTS --> IUTILS

  ITRANSLATOR --> IUTILS

  IINTERFACES --> IMODEL

  IAPP --> ISERVICE
  IAPP --> ILOGGER

  ICONST --> IMODEL

  IMETRICS --> ILOGGER
  IMETRICS --> IMODEL
```

---

**Notes:**
- Arrows indicate the direction of dependency (usage, import, call).
- Within each layer/directory there may be additional relationships not reflected at the top level.
- The diagram covers all main layers: entry points, services, repositories, models, utilities, middleware, storage, worker, summarizer, pkg, and others.
- For details on relationships between specific files or types, see the source code of the corresponding directories.
