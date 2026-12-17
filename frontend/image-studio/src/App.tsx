import { useCallback, useEffect, useRef, useState, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { GenerationPanel } from "./components/GenerationPanel";
import { Header } from "./components/Header";
import { ImageLibrary } from "./components/ImageLibrary";
import { ImagePreviewModal, type PreviewState } from "./components/ImagePreviewModal";
import { Notice } from "./components/Notice";
import { SettingsPanel } from "./components/SettingsPanel";
import { TaskQueue } from "./components/TaskQueue";
import { VisionPanel } from "./components/VisionPanel";
import { BatchRenamePanel } from "./components/BatchRenamePanel";
import { BatchGenerationPanel } from "./components/BatchGenerationPanel";
import { StorageHealthBanner } from "./components/StorageHealthBanner";
import { LanguageSwitcher } from "./components/LanguageSwitcher";


import { useImageTasks } from "./hooks/useImageTasks";
import { useSettings } from "./hooks/useSettings";
import { toFriendlyError } from "./lib/errors";
import { parseAdvancedJson } from "./lib/parseAdvancedJson";
import { stripGeminiSizeArtifacts } from "./lib/imageSizing";
import { DEFAULT_BATCH_FORM, DEFAULT_FORM, DEFAULT_VISION_FORM, loadBatchPrompts, saveBatchPrompts } from "./lib/storage";
import { modelRequiresStrictPng, prepareInputImage, toInputImageFile } from "./lib/imageInput";
import { getCachedInputs } from "./lib/imageCache";
import { stripInternalParams } from "./api/requestShaping";
import { createBatchId, parsePromptList } from "./lib/promptList";
import { downloadBatchZip, getTaskBatchId } from "./lib/batchExport";
import type { AppSettings, BatchFormState, GenerateFormState, ImageTask, InputImageFile, ReuseParamsPayload, VisionFormState } from "./types";


function validateRequest(
  settings: AppSettings,
  form: GenerateFormState,
  messages: {
    apiKeyRequired: string;
    apiBaseUrlRequired: string;
    modelRequired: string;
    promptRequired: string;
  },
) {
  if (!settings.apiKey.trim()) {
    throw new Error(messages.apiKeyRequired);
  }

  if (!settings.baseUrl.trim()) {
    throw new Error(messages.apiBaseUrlRequired);
  }

  if (!settings.model.trim()) {
    throw new Error(messages.modelRequired);
  }

  if (!form.prompt.trim()) {
    throw new Error(messages.promptRequired);
  }
}

function normalizeForm(form: GenerateFormState): GenerateFormState {
  return {
    ...form,
    prompt: form.prompt.trim(),
    count: Math.max(1, Math.floor(Number.isFinite(form.count) ? form.count : 1)),
    size: form.size.trim() || "1024x1024",
  };
}

function validateVisionRequest(
  settings: AppSettings,
  form: VisionFormState,
  messages: {
    apiKeyRequired: string;
    apiBaseUrlRequired: string;
    visionModelRequired: string;
    promptRequired: string;
    imageRequired: string;
  },
) {
  if (!settings.apiKey.trim()) {
    throw new Error(messages.apiKeyRequired);
  }

  if (!settings.baseUrl.trim()) {
    throw new Error(messages.apiBaseUrlRequired);
  }

  if (!settings.visionModel.trim()) {
    throw new Error(messages.visionModelRequired);
  }

  if (!form.prompt.trim()) {
    throw new Error(messages.promptRequired);
  }

  if (form.inputImages.length === 0) {
    throw new Error(messages.imageRequired);
  }
}

type WorkspacePanel = "tasks" | "library";
type WorkspaceMode = "generate" | "vision" | "rename" | "batch";

const MODE_ICONS: Record<WorkspaceMode, ReactNode> = {
  generate: (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2} strokeLinecap="round" strokeLinejoin="round" className="h-3.5 w-3.5 shrink-0">
      <path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9L12 3z" />
      <path d="M19 15l.7 1.8L21.5 17.5l-1.8.7L19 20l-.7-1.8-1.8-.7 1.8-.7L19 15z" />
    </svg>
  ),
  vision: (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2} strokeLinecap="round" strokeLinejoin="round" className="h-3.5 w-3.5 shrink-0">
      <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7z" />
      <circle cx="12" cy="12" r="3" />
    </svg>
  ),
  batch: (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2} strokeLinecap="round" strokeLinejoin="round" className="h-3.5 w-3.5 shrink-0">
      <rect x="3" y="3" width="7" height="7" rx="1.5" />
      <rect x="14" y="3" width="7" height="7" rx="1.5" />
      <rect x="3" y="14" width="7" height="7" rx="1.5" />
      <rect x="14" y="14" width="7" height="7" rx="1.5" />
    </svg>
  ),
  rename: (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={2} strokeLinecap="round" strokeLinejoin="round" className="h-3.5 w-3.5 shrink-0">
      <path d="M12 20h9" />
      <path d="M16.5 3.5a2.121 2.121 0 013 3L7 19l-4 1 1-4L16.5 3.5z" />
    </svg>
  ),
};

/** Build an {@link InputImageFile} from a File with a fresh object URL. */
function makeInputImageFile(file: File, width = 0, height = 0): InputImageFile {
  return {
    id: crypto.randomUUID ? crypto.randomUUID() : `${Date.now()}-${Math.random().toString(36).slice(2)}`,
    file,
    previewUrl: URL.createObjectURL(file),
    width,
    height,
  };
}

function formatCacheBytes(value: number) {
  if (value < 1024) return `${value} B`;
  if (value < 1024 * 1024) return `${(value / 1024).toFixed(1)} KB`;
  return `${(value / 1024 / 1024).toFixed(1)} MB`;
}

export default function App() {
  const { i18n, t } = useTranslation();
  const { settings, setSettings, resetSettings } = useSettings();
  const [form, setForm] = useState<GenerateFormState>(DEFAULT_FORM);
  const [visionForm, setVisionForm] = useState<VisionFormState>(DEFAULT_VISION_FORM);
  const [batchForm, setBatchForm] = useState<BatchFormState>(() => ({
    ...DEFAULT_BATCH_FORM,
    promptsText: loadBatchPrompts(),
  }));
  const [formError, setFormError] = useState("");
  const [visionError, setVisionError] = useState("");
  const [batchError, setBatchError] = useState("");
  const [currentBatchId, setCurrentBatchId] = useState<string | null>(() => {
    try {
      return localStorage.getItem("openai-image-webui:current-batch-id");
    } catch {
      return null;
    }
  });
  const [isExportingBatch, setIsExportingBatch] = useState(false);

  useEffect(() => {
    try {
      if (currentBatchId) {
        localStorage.setItem("openai-image-webui:current-batch-id", currentBatchId);
      } else {
        localStorage.removeItem("openai-image-webui:current-batch-id");
      }
    } catch {
      // Ignore localStorage failures.
    }
  }, [currentBatchId]);

  const [preview, setPreview] = useState<PreviewState | null>(null);
  const [activePanel, setActivePanel] = useState<WorkspacePanel>("tasks");
  const [activeMode, setActiveMode] = useState<WorkspaceMode>("generate");
  const outputRef = useRef<HTMLDivElement>(null);
  const [settingsOpen, setSettingsOpen] = useState(() => !settings.apiKey.trim());
  const [panelCollapsed, setPanelCollapsed] = useState(false);

  useEffect(() => {
    if (!settingsOpen) return;
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setSettingsOpen(false);
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [settingsOpen]);

  // On mobile the output sits far below the form, and on desktop a long task list can scroll it away.
  const showOutput = useCallback(() => {
    setActivePanel("tasks");
    requestAnimationFrame(() => {
      const top = outputRef.current?.getBoundingClientRect().top;
      if (top !== undefined && (top < 0 || top > window.innerHeight / 2)) {
        outputRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });
      }
    });
  }, []);

  const {
    tasks,
    cacheStats,
    addTasks,
    addVisionTask,
    addBatchTasks,
    retryBatchErrors,
    retryTask,

    cancelTask,
    removeTask,
    clearTaskImage,
    clearCachedImages,
    clearTasks,
    getPendingInputs,
  } = useImageTasks(settings);

  const [toast, setToast] = useState<string>("");

  const openPreview = useCallback((url: string, gallery: string[] = []) => {
    const index = gallery.indexOf(url);
    setPreview(index >= 0 ? { urls: gallery, index } : { urls: [url], index: 0 });
  }, []);
  const navigatePreview = useCallback((index: number) => {
    setPreview((current) => (current ? { ...current, index } : current));
  }, []);
  const closePreview = useCallback(() => setPreview(null), []);

  const activeTaskCount = tasks.filter(
    (task) => task.status === "pending" || task.status === "running",
  ).length;

  // Auto-dismiss toast after 3 seconds
  useEffect(() => {
    if (!toast) return;
    const timer = setTimeout(() => setToast(""), 3000);
    return () => clearTimeout(timer);
  }, [toast]);

  useEffect(() => {
    const language = i18n.resolvedLanguage?.startsWith("zh") ? "zh-CN" : "en";
    document.documentElement.lang = language;
    document.title = t("meta.title");
    document
      .querySelector('meta[name="description"]')
      ?.setAttribute("content", t("meta.description"));
  }, [i18n.resolvedLanguage, t]);

  // These are passed to memo()-wrapped panels, so they must be stable —
  // otherwise every App render defeats the memoization entirely.
  const updateForm = useCallback((next: Partial<GenerateFormState>) => {
    setForm((current) => ({ ...current, ...next }));
  }, []);

  const updateVisionForm = useCallback((next: Partial<VisionFormState>) => {
    setVisionForm((current) => ({ ...current, ...next }));
  }, []);

  const updateBatchForm = useCallback((next: Partial<BatchFormState>) => {
    setBatchForm((current) => {
      const merged = { ...current, ...next };
      if (typeof next.promptsText === "string") {
        saveBatchPrompts(next.promptsText);
      }
      return merged;
    });
  }, []);

const handleReuseParams = useCallback((payload: ReuseParamsPayload) => {
    // Gemini models store auto-derived aspect_ratio / image_size in
    // extraParams and an auto-appended "--ar X:Y" in the prompt. Restoring
    // them verbatim locks the size — subsequent form.size changes get
    // ignored by buildCompatibleImageRequest (the "改尺寸都无效" bug). Strip
    // them here so form.size stays the single source of truth. No-op for
    // non-Gemini models.
    // Internal keys (_batchId / _batchIndex) must not follow into the generate
    // form, or the new task gets counted as part of the old batch.
    const { prompt: cleanPrompt, extraParams: cleanExtra } = stripGeminiSizeArtifacts(
      payload.model,
      payload.prompt,
      payload.extraParams && stripInternalParams(payload.extraParams),
    );

    console.log("[reuseParams] handleReuseParams", {
      model: payload.model,
      inputImageCount: payload.inputImages?.length ?? 0,
      hasMask: !!payload.maskImage,
      inputImagesLost: payload.inputImagesLost,
      strippedGeminiArtifacts: cleanPrompt !== payload.prompt || cleanExtra !== payload.extraParams,
    });

    // Update settings (model + responseFormat)
    setSettings({
      model: payload.model,
      responseFormat: payload.responseFormat,
    });

// Update form (prompt + size + advancedJson + inputImages + maskImage).
    // The functional form lets us revoke the object URLs of the images we are
    // replacing — otherwise repeated "reuse params" leaks a blob every time.
    setForm((current) => {
      const nextImages = payload.inputImages ?? [];
      const nextMask = payload.maskImage ?? null;
      const keptUrls = new Set(nextImages.map((image) => image.previewUrl));

      if (nextMask) {
        keptUrls.add(nextMask.previewUrl);
      }

      for (const image of current.inputImages) {
        if (!keptUrls.has(image.previewUrl)) {
          URL.revokeObjectURL(image.previewUrl);
        }
      }

      if (current.maskImage && !keptUrls.has(current.maskImage.previewUrl)) {
        URL.revokeObjectURL(current.maskImage.previewUrl);
      }

      return {
        prompt: cleanPrompt,
        count: 1,
        size: payload.size,
        advancedJson: cleanExtra && Object.keys(cleanExtra).length > 0
          ? JSON.stringify(cleanExtra, null, 2)
          : "",
        inputImages: nextImages,
        maskImage: nextMask,
      };
    });

    // Switch back to the generate workspace so the applied params are
    // actually visible — the form lives behind the mode switch.
    setActiveMode("generate");
    setActivePanel("tasks");
    setFormError("");
    window.scrollTo({ top: 0, behavior: "smooth" });

    // Show toast
    if (payload.inputImagesLost) {
      setToast(t("tasks.messages.paramsAppliedInputsLost"));
    } else {
      setToast(t("tasks.messages.paramsApplied"));
    }
  }, [setSettings, t]);

  /**
   * Build a ReuseParamsPayload from an ImageTask, checking in-memory inputs.
   * Async because recovered File blobs need decoding to recover their real
   * dimensions — GenerationPanel uses those for the native-resolution button
   * and for mask size validation.
   */
  const buildReusePayloadFromTask = useCallback(async (task: ImageTask): Promise<ReuseParamsPayload> => {
    const isEdit = task.mode === "edit";
    const memoryInputs = getPendingInputs(task.id);
    // In-memory inputs are dropped once a task succeeds; the persisted copy
    // stored with the cached result survives that and page reloads.
    const pending = isEdit && !memoryInputs?.images.length
      ? await getCachedInputs(task.id).catch(() => null)
      : memoryInputs;
    const hasInputs = isEdit && pending && pending.images.length > 0;

    // The generate and batch forms both keep their inputImages after a
    // successful submit (so the user can tweak & re-submit). The in-memory
    // File blobs held in pendingInputs are released once the task succeeds,
    // so when reusing an edit task whose blobs are gone, fall back to the
    // form that originally supplied the images before declaring them "lost".
    // Batch tasks were created from the batch form; single edits from the
    // generate form. In the common "just uploaded, just generated, now
    // reuse" flow the images are still right there - no reason to tell the
    // user they're gone.
    const isBatchTask = !!getTaskBatchId(task);
    const fallbackSource = isBatchTask ? batchForm.inputImages : form.inputImages;
    const fallbackAvailable = isEdit && !hasInputs && fallbackSource.length > 0;

    // Only truly lost when there are neither in-memory inputs nor a form
    // fallback.
    const inputImagesLost = isEdit && !hasInputs && !fallbackAvailable;

    console.log("[reuseParams] buildReusePayloadFromTask", {
      taskId: task.id,
      taskMode: task.mode,
      taskStatus: task.status,
      hasPendingInputs: !!pending,
      pendingImageCount: pending?.images.length ?? 0,
      isBatchTask,
      fallbackImageCount: fallbackSource.length,
      hasFormMask: !!form.maskImage,
      hasInputs,
      fallbackAvailable,
      inputImagesLost,
    });

    let inputImages: InputImageFile[] | undefined;
    let maskImage: InputImageFile | null | undefined;

    if (hasInputs && pending) {
      inputImages = await Promise.all(pending.images.map((file: File) => toInputImageFile(file)));
      maskImage = pending.mask ? await toInputImageFile(pending.mask) : null;
    } else if (fallbackAvailable) {
      if (isBatchTask) {
        // The batch form's images are about to move into the generate form.
        // Clone them with fresh object URLs so they don't share previewUrl
        // lifetime with the batch form - revoking one when removed from the
        // generate form must not break the batch form's copy.
        inputImages = fallbackSource.map((item) =>
          makeInputImageFile(item.file, item.width, item.height),
        );
        maskImage = null; // batch tasks never carry a mask
      } else {
        // Reuse the generate form's existing InputImageFile entries as-is -
        // their previewUrls are already valid, and they stay in the same
        // form, so no need to mint new object URLs (which would also leak
        // the old ones).
        inputImages = form.inputImages;
        maskImage = form.maskImage;
      }
    }

    return {
      model: task.model,
      prompt: task.prompt,
      size: task.size,
      responseFormat: task.responseFormat,
      extraParams: task.extraParams,
      inputImages,
      maskImage,
      inputImagesLost,
    };
  }, [batchForm.inputImages, form.inputImages, form.maskImage, getPendingInputs]);

  const handleReuseTask = useCallback(
    (task: ImageTask) => {
      void buildReusePayloadFromTask(task).then(handleReuseParams);
    },
    [buildReusePayloadFromTask, handleReuseParams],
  );

  /** Load a generated image into the generate form as the edit source. */
  const handleEditImage = useCallback(async (imageUrl: string) => {
    setActiveMode("generate");
    setFormError("");
    window.scrollTo({ top: 0, behavior: "smooth" });

    try {
      const blob = await (await fetch(imageUrl)).blob();
      const type = blob.type || "image/png";
      const image = await prepareInputImage(
        new File([blob], `edit-source.${type.split("/")[1] || "png"}`, { type }),
        { strictPngOnly: modelRequiresStrictPng(settings.model) },
      );

      setForm((current) => {
        for (const item of current.inputImages) URL.revokeObjectURL(item.previewUrl);
        if (current.maskImage) URL.revokeObjectURL(current.maskImage.previewUrl);
        return {
          ...current,
          inputImages: [image],
          maskImage: null,
          size: `${image.width}x${image.height}`,
        };
      });
      setToast(t("tasks.messages.editImageLoaded"));
    } catch (error) {
      setFormError(
        toFriendlyError(error, {
          unknown: t("errors.unknown"),
          requestFailed: t("errors.requestFailed"),
        }),
      );
    }
  }, [settings.model, t]);

  const handleGenerate = useCallback(() => {
    setFormError("");

    try {
      const normalizedForm = normalizeForm(form);
      validateRequest(settings, normalizedForm, {
        apiKeyRequired: t("errors.apiKeyRequired"),
        apiBaseUrlRequired: t("errors.apiBaseUrlRequired"),
        modelRequired: t("errors.modelRequired"),
        promptRequired: t("errors.promptRequired"),
      });
      const extraParams = parseAdvancedJson(normalizedForm.advancedJson, {
        invalidJson: t("errors.advancedJsonInvalid"),
        mustBeObject: t("errors.advancedJsonObject"),
      });
      addTasks(normalizedForm, extraParams);
      showOutput();
      // Keep inputImages/maskImage in the form — user may want to tweak the
      // prompt and re-submit. Revoking their object URLs here would break
      // the in-flight task's preview data too. They get cleared when the
      // user explicitly removes them.
      setForm((current) => ({ ...current, count: normalizedForm.count, size: normalizedForm.size }));

    } catch (error) {
      setFormError(
        toFriendlyError(error, {
          unknown: t("errors.unknown"),
          requestFailed: t("errors.requestFailed"),
        }),
      );
    }
  }, [addTasks, form, settings, showOutput, t]);

  const handleAnalyzeImages = useCallback(() => {
    setVisionError("");

    try {
      const normalizedForm = {
        ...visionForm,
        prompt: visionForm.prompt.trim(),
      };
      validateVisionRequest(settings, normalizedForm, {
        apiKeyRequired: t("errors.apiKeyRequired"),
        apiBaseUrlRequired: t("errors.apiBaseUrlRequired"),
        visionModelRequired: t("errors.visionModelRequired"),
        promptRequired: t("errors.promptRequired"),
        imageRequired: t("errors.visionImageRequired"),
      });
      const extraParams = parseAdvancedJson(normalizedForm.advancedJson, {
        invalidJson: t("errors.advancedJsonInvalid"),
        mustBeObject: t("errors.advancedJsonObject"),
      });
      addVisionTask(normalizedForm, extraParams);
      showOutput();
      setVisionForm((current) => ({ ...current, prompt: normalizedForm.prompt }));
    } catch (error) {
      setVisionError(
        toFriendlyError(error, {
          unknown: t("errors.unknown"),
          requestFailed: t("errors.requestFailed"),
        }),
      );
    }
  }, [addVisionTask, settings, showOutput, t, visionForm]);

  const handleBatchGenerate = useCallback(() => {
    setBatchError("");

    try {
      if (!settings.apiKey.trim()) throw new Error(t("errors.apiKeyRequired"));
      if (!settings.baseUrl.trim()) throw new Error(t("errors.apiBaseUrlRequired"));
      if (!settings.model.trim()) throw new Error(t("errors.modelRequired"));

      const parsed = parsePromptList(batchForm.promptsText);
      if (parsed.prompts.length === 0) {
        throw new Error(t("errors.batchPromptsRequired"));
      }

      const extraParams = parseAdvancedJson(batchForm.advancedJson, {
        invalidJson: t("errors.advancedJsonInvalid"),
        mustBeObject: t("errors.advancedJsonObject"),
      });

      const batchId = createBatchId();
      addBatchTasks({
        prompts: parsed.prompts,
        inputImages: batchForm.inputImages,
        size: batchForm.size.trim() || "1024x1024",
        countPerPrompt: Math.max(1, Math.floor(batchForm.countPerPrompt || 1)),
        extraParams,
        batchId,
      });
      setCurrentBatchId(batchId);
      showOutput();
    } catch (error) {
      setBatchError(
        toFriendlyError(error, {
          unknown: t("errors.unknown"),
          requestFailed: t("errors.requestFailed"),
        }),
      );
    }
  }, [addBatchTasks, batchForm, settings, showOutput, t]);

  const handleRetryBatchErrors = useCallback(() => {
    if (!currentBatchId) return;
    const restoreFiles = batchForm.inputImages.map((item) => item.file);
    retryBatchErrors(currentBatchId, restoreFiles.length > 0 ? restoreFiles : undefined);
  }, [batchForm.inputImages, currentBatchId, retryBatchErrors]);

  const handleExportBatch = useCallback(async () => {
    if (!currentBatchId) return;
    setIsExportingBatch(true);
    try {
      const result = await downloadBatchZip(tasks, currentBatchId);
      setToast(t("batch.actions.exportDone", { exported: result.exported, missing: result.missing }));
    } catch (error) {
      setBatchError(
        toFriendlyError(error, {
          unknown: t("errors.unknown"),
          requestFailed: t("errors.requestFailed"),
        }),
      );
    } finally {
      setIsExportingBatch(false);
    }
  }, [currentBatchId, t, tasks]);

  const handleExportBatchClick = useCallback(() => {
    void handleExportBatch();
  }, [handleExportBatch]);

  const taskStats = { pending: 0, running: 0, success: 0, error: 0 };
  for (const task of tasks) {
    if (task.status in taskStats) {
      taskStats[task.status as keyof typeof taskStats] += 1;
    }
  }

  const renderOutputPanel = () =>
    activePanel === "tasks" ? (
      <TaskQueue
        tasks={tasks}
        onPreview={openPreview}
        onRetry={retryTask}
        onCancel={cancelTask}
        onRemove={removeTask}
        onClearTaskImage={clearTaskImage}
        onReuseParams={handleReuseTask}
        onEditImage={handleEditImage}
      />
    ) : (
      <ImageLibrary
        stats={cacheStats}
        onPreview={openPreview}
        onDeleteImage={clearTaskImage}
        onReuseParams={handleReuseParams}
        onEditImage={handleEditImage}
        onClearImageCache={clearCachedImages}
      />
    );

  const renderPanelTabs = (dark = true) => (
    <div className="flex gap-1">
      {(["tasks", "library"] as const).map((panel) => {
        const badge = panel === "tasks" ? activeTaskCount : cacheStats.count;
        const active = activePanel === panel;
        return (
          <button
            key={panel}
            type="button"
            aria-pressed={active}
            className={`inline-flex items-center gap-1.5 rounded-md px-2.5 py-1 text-xs font-medium transition ${
              active
                ? dark
                  ? "bg-slate-900 text-white"
                  : "bg-slate-100 text-slate-900"
                : "text-slate-500 hover:bg-slate-100 hover:text-slate-900"
            }`}
            onClick={() => setActivePanel(panel)}
          >
            {t(`workspace.tabs.${panel}`)}
            {badge > 0 ? (
              <span
                className={`rounded-full px-1.5 text-[10px] leading-4 ${
                  active ? "bg-white/20 text-white" : "bg-slate-200 text-slate-600"
                }`}
              >
                {badge}
              </span>
            ) : null}
          </button>
        );
      })}
    </div>
  );

  const activeModePanel =
    activeMode === "vision" ? (
      <VisionPanel
        form={visionForm}
        error={visionError}
        visionModel={settings.visionModel}
        onChange={updateVisionForm}
        onSubmit={handleAnalyzeImages}
      />
    ) : activeMode === "batch" ? (
      <BatchGenerationPanel
        form={batchForm}
        error={batchError}
        model={settings.model}
        tasks={tasks}
        currentBatchId={currentBatchId}
        isExporting={isExportingBatch}
        onChange={updateBatchForm}
        onSubmit={handleBatchGenerate}
        onRetryBatchErrors={handleRetryBatchErrors}
        onExportBatch={handleExportBatchClick}
      />
    ) : (
      <BatchRenamePanel settings={settings} />
    );

  return (
    <div className="flex h-screen min-h-0 flex-col overflow-hidden bg-slate-50 text-slate-900">
      <Header
        settings={settings}
        taskCount={tasks.length}
        onOpenSettings={() => setSettingsOpen(true)}
        onClearTasks={clearTasks}
      />

      <nav
        aria-label={t("header.title")}
        className="flex shrink-0 items-center gap-1 overflow-x-auto border-b border-slate-200 bg-white px-3"
      >
        {(["generate", "vision", "batch", "rename"] as const).map((mode) => (
          <button
            key={mode}
            type="button"
            aria-pressed={activeMode === mode}
            title={t(`workspace.modeDescriptions.${mode}`)}
            className={`inline-flex shrink-0 items-center gap-1.5 border-b-2 px-3 py-2.5 text-sm transition ${
              activeMode === mode
                ? "border-slate-900 font-medium text-slate-900"
                : "border-transparent text-slate-500 hover:text-slate-900"
            }`}
            onClick={() => setActiveMode(mode)}
          >
            {MODE_ICONS[mode]}
            {t(`workspace.modes.${mode}`)}
          </button>
        ))}
      </nav>

      <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto p-3 md:p-4 lg:overflow-hidden">
        <StorageHealthBanner />

        {activeMode === "generate" ? (
          <div className="flex min-h-0 flex-1 flex-col gap-3">
            <div
              className={`grid min-h-0 flex-1 gap-3 ${
                panelCollapsed ? "" : "lg:grid-cols-[minmax(0,1fr)_280px]"
              }`}
            >
              <section className="flex min-h-[260px] flex-col rounded-xl border border-slate-200 bg-white lg:min-h-0">
                <div className="flex shrink-0 items-center justify-between gap-2 border-b border-slate-100 px-4 py-2.5">
                  <div className="flex items-center gap-2">
                    <h2 className="text-sm font-medium text-slate-900">{t("workspace.canvasTitle")}</h2>
                    <span className="text-xs text-slate-400">{t(`workspace.tabs.${activePanel}`)}</span>
                  </div>
                  {panelCollapsed ? (
                    <button
                      type="button"
                      className="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-600 transition hover:bg-slate-50"
                      onClick={() => setPanelCollapsed(false)}
                    >
                      {t("workspace.expandPanel")}
                    </button>
                  ) : null}
                </div>
                <div ref={outputRef} className="min-h-0 flex-1 overflow-y-auto p-4">
                  {renderOutputPanel()}
                </div>
              </section>

              {!panelCollapsed ? (
                <aside className="flex min-h-0 flex-col rounded-xl border border-slate-200 bg-white">
                  <div className="flex shrink-0 items-center justify-between gap-2 border-b border-slate-100 px-3 py-2">
                    {renderPanelTabs()}
                    <button
                      type="button"
                      className="shrink-0 rounded-md px-2 py-1 text-xs text-slate-500 transition hover:bg-slate-100 hover:text-slate-900"
                      onClick={() => setPanelCollapsed(true)}
                    >
                      {t("workspace.collapse")}
                    </button>
                  </div>
                  <div className="min-h-0 flex-1 space-y-3 overflow-y-auto p-3">
                    {activePanel === "tasks" ? (
                      <>
                        <p className="text-xs text-slate-500">{t("tasks.stats", taskStats)}</p>
                        {tasks.length === 0 ? (
                          <div className="rounded-lg border border-dashed border-slate-200 bg-slate-50 px-3 py-6 text-center text-xs leading-5 text-slate-500">
                            {t("tasks.empty")}
                          </div>
                        ) : (
                          <>
                            <div className="space-y-1.5">
                              {tasks.slice(0, 12).map((task) => (
                                <button
                                  key={task.id}
                                  type="button"
                                  disabled={!task.imageUrl}
                                  onClick={() => task.imageUrl && openPreview(task.imageUrl)}
                                  className="flex w-full items-center gap-2 rounded-lg border border-slate-100 bg-slate-50/70 px-2 py-1.5 text-left transition enabled:hover:border-slate-200 enabled:hover:bg-white disabled:cursor-default"
                                >
                                  {task.imageUrl ? (
                                    <img src={task.imageUrl} alt="" className="h-8 w-8 shrink-0 rounded object-cover" />
                                  ) : (
                                    <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded bg-slate-200 text-[10px] text-slate-500">
                                      {task.status === "pending" || task.status === "running" ? "…" : "-"}
                                    </span>
                                  )}
                                  <span className="min-w-0 flex-1">
                                    <span className="block truncate text-xs text-slate-700">
                                      {task.prompt || t("tasks.noImageYet")}
                                    </span>
                                    <span className="block truncate text-[11px] text-slate-400">{task.model}</span>
                                  </span>
                                  <span className="shrink-0 rounded-full bg-white px-1.5 py-0.5 text-[10px] text-slate-500">
                                    {t(`tasks.status.${task.status}`)}
                                  </span>
                                </button>
                              ))}
                            </div>
                            <p className="text-[11px] text-slate-400">{t("workspace.panelHint")}</p>
                          </>
                        )}
                      </>
                    ) : (
                      <>
                        <p className="text-xs text-slate-600">
                          {t("tasks.cache.summary", {
                            count: cacheStats.count,
                            size: formatCacheBytes(cacheStats.size),
                          })}
                        </p>
                        <p className="text-xs leading-5 text-slate-500">{t("workspace.libraryPanelHint")}</p>
                      </>
                    )}
                  </div>
                </aside>
              ) : null}
            </div>

            <div className="shrink-0">
              <GenerationPanel
                form={form}
                error={formError}
                model={settings.model}
                onChange={updateForm}
                onSubmit={handleGenerate}
              />
            </div>
          </div>
        ) : (
          <div className="grid min-h-0 flex-1 gap-3 lg:grid-cols-[380px_minmax(0,1fr)] lg:overflow-hidden">
            <div className="min-h-0 space-y-3 overflow-y-auto pr-1">
              {activeModePanel}
              <Notice>{t("notice.cors")}</Notice>
            </div>
            <section className="flex min-h-[260px] flex-col rounded-xl border border-slate-200 bg-white lg:min-h-0">
              <div className="flex shrink-0 items-center justify-between gap-2 border-b border-slate-100 px-4 py-2">
                <div className="flex items-center gap-2">
                  <h2 className="text-sm font-medium text-slate-900">{t("workspace.canvasTitle")}</h2>
                  <span className="text-xs text-slate-400">{t(`workspace.tabs.${activePanel}`)}</span>
                </div>
                {renderPanelTabs()}
              </div>
              <div ref={outputRef} className="min-h-0 flex-1 overflow-y-auto p-4">
                {renderOutputPanel()}
              </div>
            </section>
          </div>
        )}
      </div>

      {settingsOpen ? (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
          role="dialog"
          aria-modal="true"
          aria-label={t("settings.title")}
          onClick={(event) => {
            if (event.target === event.currentTarget) setSettingsOpen(false);
          }}
        >
          <div className="flex max-h-[88vh] w-full max-w-lg flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-xl">
            <div className="flex shrink-0 items-center justify-between gap-3 border-b border-slate-200 px-4 py-3">
              <h2 className="text-sm font-semibold text-slate-900">{t("settings.title")}</h2>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  className="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-600 transition hover:bg-slate-50"
                  onClick={() => resetSettings()}
                >
                  {t("settings.reset")}
                </button>
                <button
                  type="button"
                  className="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-600 transition hover:bg-slate-50"
                  onClick={() => setSettingsOpen(false)}
                >
                  {t("settings.close")}
                </button>
              </div>
            </div>
            <div className="min-h-0 flex-1 space-y-4 overflow-y-auto p-4">
              <p className="text-xs text-slate-500">{t("settings.subtitle")}</p>
              <SettingsPanel settings={settings} onChange={setSettings} />
              <Notice>{t("notice.cors")}</Notice>
            </div>
            <div className="flex shrink-0 items-center justify-between gap-3 border-t border-slate-200 px-4 py-2.5">
              <LanguageSwitcher />
              <button
                type="button"
                className="rounded-lg bg-slate-900 px-4 py-1.5 text-xs font-medium text-white transition hover:bg-slate-800"
                onClick={() => setSettingsOpen(false)}
              >
                {t("settings.close")}
              </button>
            </div>
          </div>
        </div>
      ) : null}

      <ImagePreviewModal preview={preview} onNavigate={navigatePreview} onClose={closePreview} />

      {toast ? (
        <div className="fixed right-4 top-4 z-[60] rounded-lg border border-emerald-200 bg-emerald-50 px-4 py-2 text-sm font-medium text-emerald-700 shadow">
          {toast}
        </div>
      ) : null}
    </div>
  );
}
