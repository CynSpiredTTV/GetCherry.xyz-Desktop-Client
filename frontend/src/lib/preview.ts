// The tasks of a day that has not arrived, built with the website's own plan engine the way its tracker does.
import { buildSession } from '../shared/engine.js';
import { makeBench } from '../shared/ranks.js';
import { api, type Bench, type DayInfo } from './api';

export interface PreviewTask { block: string; scenario_id: string; scenario: string; runs: number; optional: boolean; cut: boolean }

export async function preview(info: DayInfo, key: string, bench: Bench): Promise<PreviewTask[]> {
  const [inputs, all] = await Promise.all([
    api.PlanInputs(),
    api.Runs({ bench: key, query: '', scenarioId: '', from: '', to: '', offset: 0, limit: 0 }),
  ]);
  const B = makeBench(key, bench);
  const settings = inputs.settings ?? {};
  const env = {
    B,
    runs: all.runs,
    settings: { ...settings, sens: inputs.sens ?? settings.sens, kinds: { [info.date]: info.kind } },
    focus: inputs.focus ?? {},
    practice: inputs.practice ?? {},
  };
  return buildSession(env, info.date).tasks.map((t: any) => ({
    block: t.block, scenario_id: t.scenario_id, scenario: B.scById[t.scenario_id]?.name ?? t.scenario_id,
    runs: t.runs, optional: !!t.optional, cut: !!t.cut,
  }));
}
