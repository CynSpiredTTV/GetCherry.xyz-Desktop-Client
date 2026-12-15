// Typed calls to the Go side. Everything that talks to Cherry happens there: the web view never does.

export interface Action { label: string; method: string }
export interface Row { id: string; time: string; scenario: string; score: string; pb: string; note: string; tone: string; actions: Action[] }
export interface UI {
  signedIn: boolean; version: string; server: string; devServer: boolean;
  user: { username: string; displayName: string };
  bench: { key: string; label: string; title: string; family: string; multi: boolean };
  status: { tone: string; text: string; action: Action | null };
  folder: { path: string; found: boolean; manual: boolean };
  link: { code: string } | null; linkError: string;
  sync: { state: string; at: string };
  dataRev: number;
  days: { choice: string; today: string; target: string; yesterday: string; late: { text: string; button: string } | null; armed: string };
  session: Row[]; waiting: Row[]; sendAll: boolean;
  settings: { mode: string; hotkey: string; hotkeyError: string; sound: boolean; toasts: boolean; autostart: boolean; sendStats: boolean; autoRotate: boolean; sens: Record<string, string> };
  notice: { id: number; text: string };
  import: { running: boolean; total: number; done: number; imported: number; duplicate: number; skipped: number; message: string };
  imported: number;
  auto: { scenario: string; loading: boolean } | null;
  newVersion: string;
}
export interface Scenario { id: string; name: string; category: string; subcategory: string; thresholds: number[]; sort: number }
export interface PlanRef { key: string; label: string; note: string }
export interface Bench {
  label: string; ranks: string[]; colors: string[]; playlistCode: string; scenarios: Scenario[];
  family: string; familyLabel: string; familyOrder?: number; familyBlurb?: string; credit?: string; links?: { label: string; url: string }[];
  title?: string; blurb?: string; rankNote?: string; planNote?: string; cycle?: string[]; planList?: PlanRef[];
  days?: { key: string; cats: string[]; color: string; name?: string }[]; warm?: string[][]; cut?: string;
  [more: string]: unknown;
}
// One line of the player's list, from GET /benches. `listed` is true for the benchmarks the player has added.
export interface BenchInfo { key: string; label: string; title: string; family: string; family_label: string; listed: boolean; plans: PlanRef[]; plan: string }
export interface Catalog { bench: string; benches: Record<string, Bench>; order: string[]; list: BenchInfo[]; multi: boolean }
export interface Swapped { problem: string; matched: number; kept: number }
// What GET /benchmarks/:key/plans sends for a benchmark that has set plans.
export interface SetPlans {
  bench: string;
  plans: { key: string; label: string; note: string; routines: { key: string; name: string; color: string; minutes: number; code: string; stages: { name: string; rows: { id: string; runs: number }[] }[] }[] }[];
  extras: { id: string; name: string }[];
}
export interface Run {
  id: number; bench: string; date: string; scenario_id: string; scenario: string; block: string; run_no: number;
  score: number; ts: number; played_at: number | null; src: string; stats: Record<string, number> | null;
}
export interface Task {
  key: string; block: string; scenario_id: string; scenario: string; runs: number; optional: boolean; cut: boolean; done: boolean;
  logged: { id: number; run_no: number; score: number }[];
  stage?: { i: number; name: string } | null; ranked?: boolean;
}
export interface Plan {
  bench: string; date: string; n: number; kind: string; done: number; total: number;
  name?: string; plan?: string;
  focus: { subs: string[]; auto: string[]; locked: boolean; reasons: Record<string, string> };
  fit: { minutes: number | null; runs: number; pace: number };
  tasks: Task[]; next: { key: string; run_no: number } | null; order?: { key: string; run_no: number }[];
}
export interface ScenarioSummary {
  id: string; name: string; cat: string; sub: string; best: number | null; best_date: string | null; idx: number; rank: string;
  next: number | null; gap: number | null; gap_pct: number | null; runs: number; last_date: string | null;
  recent_avg: number | null; trend_pct: number | null; spread_pct: number | null; stalled: boolean;
  stats: Record<string, number> | null;
}
export interface Summary {
  today: string;
  overall: {
    idx: number; rank: string; next_rank: string | null; points: number; points_gained: number; runs: number;
    sessions_window: number; streak: { current: number; longest: number }; pace_min_per_run: number; avg_runs_per_session: number | null;
  };
  categories: { key: string; cat: string; sub: string; idx: number; rank: string; progress: number }[];
  scenarios: ScenarioSummary[];
  highlights: {
    closest_to_rank_up: { id: string; name: string; gap_pct: number }[];
    falling: { id: string; name: string; trend_pct: number }[];
    stalled: { id: string; name: string }[];
  };
  personal_bests: { date: string; scenario_id: string; name: string; from: number; to: number }[];
  activity: { date: string; runs: number; points: number }[];
  habits: { by_weekday: number[]; by_hour: number[] };
}
export interface Doc<T> { body: T | null; stale: boolean; error: string }
export interface Scan {
  supported: boolean; error: string; total: number; new: number; days: number; since: string;
  benches: { bench: string; label: string; runs: number; new: number }[];
  preview: { when: string; scenario: string; score: number; onCherry: boolean }[];
}
export interface Profile {
  username?: string; bench?: string;
  profile?: { display_name: string; country: string; sens_cm: number | null; privacy: Record<string, boolean> };
}
export interface CustomItem { id: string; runs: number }
export interface DayInfo {
  date: string; today: string; last: string; n: number; base: string; kind: string; plan: string; hasRuns: boolean;
  custom: CustomItem[]; lastCustomDate: string; lastCustom: CustomItem[]; practice: string[];
}
export interface PlanInputs { settings: Record<string, any> | null; focus: any; practice: any; sens: number | null }
export interface Filter { bench: string; query: string; scenarioId: string; from: string; to: string; offset: number; limit: number }

type Message = Promise<string>;
export interface Api {
  GetUI(): Promise<UI>; StartLink(): Message; OpenApproval(): Message; CancelLink(): Message; Disconnect(): Message;
  BrowseFolder(): Message; FindFolder(): Message; SetMode(m: string): Message; SetHotkey(c: string): Message;
  SetSound(on: boolean): Message; SetToasts(on: boolean): Message; SetAutostart(on: boolean): Message;
  SetSendStats(on: boolean): Message; SetAutoRotate(on: boolean): Message; SetServer(url: string): Message; Pause(): Message; Resume(): Message; Focused(): Promise<void>;
  SendNow(id: string): Message; SendAll(): Message; Retry(id: string): Message; Dismiss(id: string): Message; Undo(id: string): Message;
  SetDay(c: string): Message; ArmTask(key: string, scenario: string, label: string): Message; DisarmTask(): Message;
  StartNewDay(): Message; SetTime(date: string, minutes: number): Message;
  Plan(date: string): Promise<Doc<Plan>>; Summary(days: number): Promise<Doc<Summary>>; Benchmarks(): Promise<Catalog>;
  BenchPlans(key: string): Promise<SetPlans | null>; SetBench(key: string): Message; SwapPlan(date: string, to: string): Promise<Swapped>; SwitchAndSend(id: string): Message;
  Note(date: string): Promise<string>; SaveNote(date: string, text: string): Message;
  Runs(f: Filter): Promise<{ total: number; runs: Run[] }>;
  AddRun(n: { bench: string; date: string; scenarioId: string; block: string; score: number; runNo?: number }): Message;
  SetSens(scenarioId: string, value: string): Message;
  Play(scenarioId: string): Message;
  StartAuto(): Message;
  StopAuto(): Message;
  Day(date: string): Promise<DayInfo>; PlanInputs(): Promise<PlanInputs>; MoveRun(id: number, date: string): Message;
  SetKind(date: string, kind: string): Message; SetCustom(date: string, list: CustomItem[]): Message;
  SetFocus(date: string, subs: string[]): Message; SetPractice(date: string, ids: string[]): Message;
  EditRun(id: number, score: number): Message; RemoveRun(id: number): Message;
  Profile(): Promise<Profile>; SaveProfile(fields: Record<string, unknown>): Message;
  ScanOld(): Promise<Scan>; StartImport(benches: string[]): Message; StopImport(): Message; RemoveImported(): Message;
  OpenSite(path: string): Message; Download(): Message; Copy(text: string): Message; OpenLogFolder(): Message;
  Avatar(): Promise<string>; SaveImage(name: string, image: string): Promise<{ path: string; problem: string }>;
}

declare global {
  interface Window {
    go: { main: { App: any } };
    runtime: { EventsOn(name: string, fn: (data: any) => void): void };
  }
}

export const api = new Proxy({}, {
  get: (_, name: string) => (...args: unknown[]) => window.go.main.App[name](...args),
}) as Api;
