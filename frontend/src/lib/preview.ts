// The tasks of a day that has not arrived, built with the website's own plan engine the way its tracker does.
import { buildSession, planOn, CHERRY } from '../shared/engine.js';
import { api, type DayInfo } from './api';
import { benchFor } from './bench';

export interface PreviewTask {
  block: string; scenario_id: string; scenario: string; runs: number; optional: boolean; cut: boolean;
  stage?: string; ranked: boolean;
}

export async function preview(info: DayInfo, key: string): Promise<PreviewTask[]> {
  const [inputs, all, made] = await Promise.all([
    api.PlanInputs(),
    api.Runs({ bench: key, query: '', scenarioId: '', from: '', to: '', offset: 0, limit: 0 }),
    benchFor(key),
  ]);
  if (!made) return [];
  const { B } = made;
  const settings = inputs.settings ?? {};
  // as the website does it: on Cherry's splits only this day is pinned; on a set plan every pinned day stays, so the
  // routine this day gets follows from the ones before it
  const onCherry = planOn(settings, info.date, B) === CHERRY;
  const env = {
    B,
    runs: all.runs,
    settings: { ...settings, sens: inputs.sens ?? settings.sens, kinds: { ...(onCherry ? {} : settings.kinds ?? {}), [info.date]: info.kind } },
    focus: inputs.focus ?? {},
    practice: inputs.practice ?? {},
  };
  return buildSession(env, info.date).tasks.map((t: any) => ({
    block: t.block, scenario_id: t.scenario_id, scenario: B.scById[t.scenario_id]?.name ?? t.scenario_id,
    runs: t.runs, optional: !!t.optional, cut: !!t.cut, stage: t.stage?.name, ranked: (B.scById[t.scenario_id]?.thresholds?.length ?? 0) > 0,
  }));
}