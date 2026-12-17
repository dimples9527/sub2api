import { useTranslation } from "react-i18next";
import type { AppSettings } from "../types";

interface HeaderProps {
  settings: AppSettings;
  taskCount: number;
  onOpenSettings: () => void;
  onClearTasks: () => void;
}

export function Header({ settings, taskCount, onOpenSettings, onClearTasks }: HeaderProps) {
  const { t } = useTranslation();
  const hasKey = settings.apiKey.trim().length > 0;

  return (
    <header className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-200 bg-white px-4 py-2">
      <div className="flex min-w-0 flex-wrap items-center gap-2">
        <span className="inline-flex max-w-[240px] items-center truncate rounded-full border border-slate-200 bg-slate-50 px-2.5 py-1 text-xs font-medium text-slate-700">
          {t("header.modelLabel")} · {settings.model || "-"}
        </span>
        <button
          type="button"
          onClick={onOpenSettings}
          className={`inline-flex items-center rounded-full px-2.5 py-1 text-xs font-medium transition ${
            hasKey
              ? "bg-emerald-50 text-emerald-700 hover:bg-emerald-100"
              : "bg-amber-50 text-amber-700 hover:bg-amber-100"
          }`}
        >
          {hasKey ? t("header.keyReady") : t("header.keyMissing")}
        </button>
        <span className="hidden truncate text-xs text-slate-400 lg:inline">
          {t("header.baseUrlAuto")}
        </span>
      </div>
      <div className="flex items-center gap-2">
        <button
          type="button"
          onClick={onOpenSettings}
          className="inline-flex items-center justify-center rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:border-slate-300 hover:bg-slate-50"
        >
          {t("settings.title")}
        </button>
        <button
          type="button"
          onClick={() => window.confirm(t("header.clearTasksConfirm")) && onClearTasks()}
          disabled={taskCount === 0}
          className="inline-flex items-center justify-center rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-500 transition hover:border-slate-300 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {t("header.clearTasks")}
        </button>
      </div>
    </header>
  );
}
