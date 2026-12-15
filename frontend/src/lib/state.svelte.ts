import { api, type UI } from './api';

export type Route = 'today' | 'ladder' | 'progress' |'scenarios' | 'history' | 'import' | 'settings' | 'benchmarks';

// What the whole window shares: the live snapshot from Go, the open screen and a passing message.
export const app = $state({
  ui: null as UI | null,
  route: 'today' as Route,
  scenario: '', // the scenario open on the Scenarios screen
  day: '', // the date open on Today, "" for today
  message: '',
});

let timer = 0;
export function say(text: string) {
  app.message = text;
  clearTimeout(timer);
  if (text) timer = window.setTimeout(() => (app.message = ''), 8000);
}

// Runs a call that returns a sentence on failure. True when it worked.
export async function act(call: Promise<string>): Promise<boolean> {
  try {
    const problem = await call;
    say(problem);
    return !problem;
  } catch (e) {
    say(String(e));
    return false;
  }
}

export function go(route: Route, scenario?: string) {
  if (scenario !== undefined) app.scenario = scenario;
  if (route === 'today' && app.route === 'today') app.day = '';
  app.route = route;
}

export function start() {
  let notice = -1;
  const take = (ui: UI) => {
    if (notice >= 0 && ui.notice.id !== notice) say(ui.notice.text);
    notice = ui.notice.id;
    app.ui = ui;
  };
  window.runtime.EventsOn('ui', take);
  api.GetUI().then(take);
  window.addEventListener('focus', () => api.Focused());
}
