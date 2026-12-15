export namespace api {
	
	export class PlanInfo {
	    key: string;
	    label: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new PlanInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.note = source["note"];
	    }
	}
	export class BenchInfo {
	    key: string;
	    label: string;
	    title: string;
	    family: string;
	    family_label: string;
	    listed: boolean;
	    plans: PlanInfo[];
	    plan: string;
	
	    static createFrom(source: any = {}) {
	        return new BenchInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.title = source["title"];
	        this.family = source["family"];
	        this.family_label = source["family_label"];
	        this.listed = source["listed"];
	        this.plans = this.convertValues(source["plans"], PlanInfo);
	        this.plan = source["plan"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace core {
	
	export class Action {
	    label: string;
	    method: string;
	
	    static createFrom(source: any = {}) {
	        return new Action(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.method = source["method"];
	    }
	}
	export class AutoView {
	    scenario: string;
	    loading: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AutoView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scenario = source["scenario"];
	        this.loading = source["loading"];
	    }
	}
	export class Bench {
	    key: string;
	    label: string;
	    title: string;
	    family: string;
	    multi: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Bench(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.title = source["title"];
	        this.family = source["family"];
	        this.multi = source["multi"];
	    }
	}
	export class Catalog {
	    bench: string;
	    benches: Record<string, store.Bench>;
	    order: string[];
	    list: api.BenchInfo[];
	    multi: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Catalog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bench = source["bench"];
	        this.benches = this.convertValues(source["benches"], store.Bench, true);
	        this.order = source["order"];
	        this.list = this.convertValues(source["list"], api.BenchInfo);
	        this.multi = source["multi"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CustomItem {
	    id: string;
	    runs: number;
	
	    static createFrom(source: any = {}) {
	        return new CustomItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.runs = source["runs"];
	    }
	}
	export class DayInfo {
	    date: string;
	    today: string;
	    last: string;
	    n: number;
	    base: string;
	    kind: string;
	    plan: string;
	    hasRuns: boolean;
	    custom: CustomItem[];
	    lastCustomDate: string;
	    lastCustom: CustomItem[];
	    practice: string[];
	
	    static createFrom(source: any = {}) {
	        return new DayInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.today = source["today"];
	        this.last = source["last"];
	        this.n = source["n"];
	        this.base = source["base"];
	        this.kind = source["kind"];
	        this.plan = source["plan"];
	        this.hasRuns = source["hasRuns"];
	        this.custom = this.convertValues(source["custom"], CustomItem);
	        this.lastCustomDate = source["lastCustomDate"];
	        this.lastCustom = this.convertValues(source["lastCustom"], CustomItem);
	        this.practice = source["practice"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Late {
	    text: string;
	    button: string;
	
	    static createFrom(source: any = {}) {
	        return new Late(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.button = source["button"];
	    }
	}
	export class Days {
	    choice: string;
	    today: string;
	    target: string;
	    yesterday: string;
	    late?: Late;
	    armed: string;
	
	    static createFrom(source: any = {}) {
	        return new Days(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.choice = source["choice"];
	        this.today = source["today"];
	        this.target = source["target"];
	        this.yesterday = source["yesterday"];
	        this.late = this.convertValues(source["late"], Late);
	        this.armed = source["armed"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Doc {
	    body: any;
	    stale: boolean;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new Doc(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.body = source["body"];
	        this.stale = source["stale"];
	        this.error = source["error"];
	    }
	}
	export class Filter {
	    bench: string;
	    query: string;
	    scenarioId: string;
	    from: string;
	    to: string;
	    offset: number;
	    limit: number;
	
	    static createFrom(source: any = {}) {
	        return new Filter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bench = source["bench"];
	        this.query = source["query"];
	        this.scenarioId = source["scenarioId"];
	        this.from = source["from"];
	        this.to = source["to"];
	        this.offset = source["offset"];
	        this.limit = source["limit"];
	    }
	}
	export class Folder {
	    path: string;
	    found: boolean;
	    manual: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Folder(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.found = source["found"];
	        this.manual = source["manual"];
	    }
	}
	export class Importing {
	    running: boolean;
	    total: number;
	    done: number;
	    imported: number;
	    duplicate: number;
	    skipped: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Importing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.total = source["total"];
	        this.done = source["done"];
	        this.imported = source["imported"];
	        this.duplicate = source["duplicate"];
	        this.skipped = source["skipped"];
	        this.message = source["message"];
	    }
	}
	
	export class Link {
	    code: string;
	
	    static createFrom(source: any = {}) {
	        return new Link(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	    }
	}
	export class NewRun {
	    bench: string;
	    date: string;
	    scenarioId: string;
	    block: string;
	    runNo: number;
	    score: number;
	
	    static createFrom(source: any = {}) {
	        return new NewRun(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bench = source["bench"];
	        this.date = source["date"];
	        this.scenarioId = source["scenarioId"];
	        this.block = source["block"];
	        this.runNo = source["runNo"];
	        this.score = source["score"];
	    }
	}
	export class Notice {
	    id: number;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Notice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.text = source["text"];
	    }
	}
	export class OldBench {
	    bench: string;
	    label: string;
	    runs: number;
	    new: number;
	
	    static createFrom(source: any = {}) {
	        return new OldBench(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bench = source["bench"];
	        this.label = source["label"];
	        this.runs = source["runs"];
	        this.new = source["new"];
	    }
	}
	export class OldRun {
	    when: string;
	    scenario: string;
	    score: number;
	    onCherry: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OldRun(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.when = source["when"];
	        this.scenario = source["scenario"];
	        this.score = source["score"];
	        this.onCherry = source["onCherry"];
	    }
	}
	export class Page {
	    total: number;
	    runs: store.Run[];
	
	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.runs = this.convertValues(source["runs"], store.Run);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PlanInputs {
	    settings: Record<string, Array<number>>;
	    focus: number[];
	    practice: number[];
	    sens: number[];
	
	    static createFrom(source: any = {}) {
	        return new PlanInputs(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.settings = source["settings"];
	        this.focus = source["focus"];
	        this.practice = source["practice"];
	        this.sens = source["sens"];
	    }
	}
	export class Row {
	    id: string;
	    time: string;
	    scenario: string;
	    score: string;
	    pb: string;
	    note: string;
	    tone: string;
	    actions: Action[];
	
	    static createFrom(source: any = {}) {
	        return new Row(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.time = source["time"];
	        this.scenario = source["scenario"];
	        this.score = source["score"];
	        this.pb = source["pb"];
	        this.note = source["note"];
	        this.tone = source["tone"];
	        this.actions = this.convertValues(source["actions"], Action);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Scan {
	    supported: boolean;
	    error: string;
	    total: number;
	    new: number;
	    days: number;
	    since: string;
	    benches: OldBench[];
	    preview: OldRun[];
	
	    static createFrom(source: any = {}) {
	        return new Scan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.supported = source["supported"];
	        this.error = source["error"];
	        this.total = source["total"];
	        this.new = source["new"];
	        this.days = source["days"];
	        this.since = source["since"];
	        this.benches = this.convertValues(source["benches"], OldBench);
	        this.preview = this.convertValues(source["preview"], OldRun);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Settings {
	    mode: string;
	    hotkey: string;
	    hotkeyError: string;
	    sound: boolean;
	    toasts: boolean;
	    autostart: boolean;
	    sendStats: boolean;
	    autoRotate: boolean;
	    sens: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.hotkey = source["hotkey"];
	        this.hotkeyError = source["hotkeyError"];
	        this.sound = source["sound"];
	        this.toasts = source["toasts"];
	        this.autostart = source["autostart"];
	        this.sendStats = source["sendStats"];
	        this.autoRotate = source["autoRotate"];
	        this.sens = source["sens"];
	    }
	}
	export class Status {
	    tone: string;
	    text: string;
	    action?: Action;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tone = source["tone"];
	        this.text = source["text"];
	        this.action = this.convertValues(source["action"], Action);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Swapped {
	    problem: string;
	    matched: number;
	    kept: number;
	
	    static createFrom(source: any = {}) {
	        return new Swapped(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.problem = source["problem"];
	        this.matched = source["matched"];
	        this.kept = source["kept"];
	    }
	}
	export class Sync {
	    state: string;
	    at: string;
	
	    static createFrom(source: any = {}) {
	        return new Sync(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.at = source["at"];
	    }
	}
	export class User {
	    username: string;
	    displayName: string;
	
	    static createFrom(source: any = {}) {
	        return new User(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.username = source["username"];
	        this.displayName = source["displayName"];
	    }
	}
	export class UI {
	    signedIn: boolean;
	    version: string;
	    server: string;
	    devServer: boolean;
	    user: User;
	    bench: Bench;
	    status: Status;
	    folder: Folder;
	    link?: Link;
	    linkError: string;
	    sync: Sync;
	    dataRev: number;
	    days: Days;
	    session: Row[];
	    waiting: Row[];
	    sendAll: boolean;
	    settings: Settings;
	    notice: Notice;
	    import: Importing;
	    imported: number;
	    auto?: AutoView;
	    newVersion: string;
	
	    static createFrom(source: any = {}) {
	        return new UI(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.signedIn = source["signedIn"];
	        this.version = source["version"];
	        this.server = source["server"];
	        this.devServer = source["devServer"];
	        this.user = this.convertValues(source["user"], User);
	        this.bench = this.convertValues(source["bench"], Bench);
	        this.status = this.convertValues(source["status"], Status);
	        this.folder = this.convertValues(source["folder"], Folder);
	        this.link = this.convertValues(source["link"], Link);
	        this.linkError = source["linkError"];
	        this.sync = this.convertValues(source["sync"], Sync);
	        this.dataRev = source["dataRev"];
	        this.days = this.convertValues(source["days"], Days);
	        this.session = this.convertValues(source["session"], Row);
	        this.waiting = this.convertValues(source["waiting"], Row);
	        this.sendAll = source["sendAll"];
	        this.settings = this.convertValues(source["settings"], Settings);
	        this.notice = this.convertValues(source["notice"], Notice);
	        this.import = this.convertValues(source["import"], Importing);
	        this.imported = source["imported"];
	        this.auto = this.convertValues(source["auto"], AutoView);
	        this.newVersion = source["newVersion"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace main {
	
	export class Saved {
	    path: string;
	    problem: string;
	
	    static createFrom(source: any = {}) {
	        return new Saved(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.problem = source["problem"];
	    }
	}

}

export namespace store {
	
	export class Scenario {
	    id: string;
	    name: string;
	    category: string;
	    subcategory: string;
	    thresholds: number[];
	    sort: number;
	
	    static createFrom(source: any = {}) {
	        return new Scenario(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.category = source["category"];
	        this.subcategory = source["subcategory"];
	        this.thresholds = source["thresholds"];
	        this.sort = source["sort"];
	    }
	}
	export class PlanRef {
	    key: string;
	    label: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new PlanRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.note = source["note"];
	    }
	}
	export class BenchDay {
	    key: string;
	    name: string;
	    cats: string[];
	    color: string;
	
	    static createFrom(source: any = {}) {
	        return new BenchDay(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.cats = source["cats"];
	        this.color = source["color"];
	    }
	}
	export class Bench {
	    label: string;
	    family: string;
	    familyLabel: string;
	    familyOrder: number;
	    title: string;
	    ranks: string[];
	    colors: string[];
	    playlistCode: string;
	    days: BenchDay[];
	    cycle: string[];
	    planList: PlanRef[];
	    rankNote: string;
	    scenarios: Scenario[];
	
	    static createFrom(source: any = {}) {
	        return new Bench(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.family = source["family"];
	        this.familyLabel = source["familyLabel"];
	        this.familyOrder = source["familyOrder"];
	        this.title = source["title"];
	        this.ranks = source["ranks"];
	        this.colors = source["colors"];
	        this.playlistCode = source["playlistCode"];
	        this.days = this.convertValues(source["days"], BenchDay);
	        this.cycle = source["cycle"];
	        this.planList = this.convertValues(source["planList"], PlanRef);
	        this.rankNote = source["rankNote"];
	        this.scenarios = this.convertValues(source["scenarios"], Scenario);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class Run {
	    id: number;
	    bench: string;
	    date: string;
	    scenario_id: string;
	    scenario: string;
	    block: string;
	    run_no: number;
	    score: number;
	    ts: number;
	    played_at?: number;
	    src: string;
	    stats: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new Run(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.bench = source["bench"];
	        this.date = source["date"];
	        this.scenario_id = source["scenario_id"];
	        this.scenario = source["scenario"];
	        this.block = source["block"];
	        this.run_no = source["run_no"];
	        this.score = source["score"];
	        this.ts = source["ts"];
	        this.played_at = source["played_at"];
	        this.src = source["src"];
	        this.stats = source["stats"];
	    }
	}

}

