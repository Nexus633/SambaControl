export namespace appcore {
	
	export class QuickConnectDriveRequest {
	    profileId?: string;
	    host?: string;
	    shareName: string;
	    driveLetter: string;
	    username?: string;
	    password?: string;
	    savePassword: boolean;
	    guest: boolean;
	
	    static createFrom(source: any = {}) {
	        return new QuickConnectDriveRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.host = source["host"];
	        this.shareName = source["shareName"];
	        this.driveLetter = source["driveLetter"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.savePassword = source["savePassword"];
	        this.guest = source["guest"];
	    }
	}
	export class QuickMountConnectRequest {
	    profileId: string;
	    password?: string;
	    passphrase?: string;
	    sudoPassword?: string;
	
	    static createFrom(source: any = {}) {
	        return new QuickMountConnectRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.password = source["password"];
	        this.passphrase = source["passphrase"];
	        this.sudoPassword = source["sudoPassword"];
	    }
	}
	export class QuickMountData {
	    profiles: serverprofile.Profile[];
	    sharesByProfile: Record<string, Array<quickmount.CachedShare>>;
	    recentMounts: quickmount.RecentMount[];
	    activeMappings: networkdrive.Mapping[];
	    freeDrives: string[];
	
	    static createFrom(source: any = {}) {
	        return new QuickMountData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profiles = this.convertValues(source["profiles"], serverprofile.Profile);
	        this.sharesByProfile = this.convertValues(source["sharesByProfile"], Array<quickmount.CachedShare>, true);
	        this.recentMounts = this.convertValues(source["recentMounts"], quickmount.RecentMount);
	        this.activeMappings = this.convertValues(source["activeMappings"], networkdrive.Mapping);
	        this.freeDrives = source["freeDrives"];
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
	export class QuickMountRequest {
	    profileId?: string;
	    host?: string;
	    shareName?: string;
	    driveLetter?: string;
	    username?: string;
	    guest?: boolean;
	    compact?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new QuickMountRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.host = source["host"];
	        this.shareName = source["shareName"];
	        this.driveLetter = source["driveLetter"];
	        this.username = source["username"];
	        this.guest = source["guest"];
	        this.compact = source["compact"];
	    }
	}
	export class QuickMountSharesResult {
	    connected: boolean;
	    shares: quickmount.CachedShare[];
	    users: sambausers.User[];
	    groups: sambagroups.Group[];
	    requiresPassword?: boolean;
	    requiresPassphrase?: boolean;
	    requiresTrust?: boolean;
	    hostKeyChanged?: boolean;
	    requiresSudo?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new QuickMountSharesResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.shares = this.convertValues(source["shares"], quickmount.CachedShare);
	        this.users = this.convertValues(source["users"], sambausers.User);
	        this.groups = this.convertValues(source["groups"], sambagroups.Group);
	        this.requiresPassword = source["requiresPassword"];
	        this.requiresPassphrase = source["requiresPassphrase"];
	        this.requiresTrust = source["requiresTrust"];
	        this.hostKeyChanged = source["hostKeyChanged"];
	        this.requiresSudo = source["requiresSudo"];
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

export namespace applog {
	
	export class Entry {
	    // Go type: time
	    timestamp: any;
	    level: string;
	    message: string;
	    params?: Record<string, string>;
	    detail?: string;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.level = source["level"];
	        this.message = source["message"];
	        this.params = source["params"];
	        this.detail = source["detail"];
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

export namespace appsettings {
	
	export class Settings {
	    language: string;
	    theme?: string;
	    showSpecialShares: boolean;
	    autoCheckUpdates: boolean;
	    storageUnitSystem?: string;
	    storageUnitScale?: string;
	    startWithWindows: boolean;
	    minimizeToTrayOnClose: boolean;
	    mcpEnabled: boolean;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.theme = source["theme"];
	        this.showSpecialShares = source["showSpecialShares"];
	        this.autoCheckUpdates = source["autoCheckUpdates"];
	        this.storageUnitSystem = source["storageUnitSystem"];
	        this.storageUnitScale = source["storageUnitScale"];
	        this.startWithWindows = source["startWithWindows"];
	        this.minimizeToTrayOnClose = source["minimizeToTrayOnClose"];
	        this.mcpEnabled = source["mcpEnabled"];
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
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

export namespace hostprobe {
	
	export class ServiceStatus {
	    name: string;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ServiceStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.active = source["active"];
	    }
	}
	export class Facts {
	    osName: string;
	    osVersion: string;
	    osFamily: string;
	    initSystem: string;
	    sambaVersion: string;
	    configPath: string;
	    smbdPath: string;
	    testparmPath: string;
	    binaries: Record<string, string>;
	    serviceNames: string[];
	    configValid: boolean;
	    configPrepared: boolean;
	    preflightPassed: boolean;
	    ready: boolean;
	    packageManager: string;
	    missingPackages: string[];
	    missingCommands: string[];
	    installCommands: string[];
	    serviceCommands: string[];
	    services: ServiceStatus[];
	    aclStatus: string;
	    selinuxMode?: string;
	    firewallBackend?: string;
	    firewallStatus?: string;
	    firewallCommand?: string;
	    privilegeMode?: string;
	    issues: string[];
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new Facts(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.osName = source["osName"];
	        this.osVersion = source["osVersion"];
	        this.osFamily = source["osFamily"];
	        this.initSystem = source["initSystem"];
	        this.sambaVersion = source["sambaVersion"];
	        this.configPath = source["configPath"];
	        this.smbdPath = source["smbdPath"];
	        this.testparmPath = source["testparmPath"];
	        this.binaries = source["binaries"];
	        this.serviceNames = source["serviceNames"];
	        this.configValid = source["configValid"];
	        this.configPrepared = source["configPrepared"];
	        this.preflightPassed = source["preflightPassed"];
	        this.ready = source["ready"];
	        this.packageManager = source["packageManager"];
	        this.missingPackages = source["missingPackages"];
	        this.missingCommands = source["missingCommands"];
	        this.installCommands = source["installCommands"];
	        this.serviceCommands = source["serviceCommands"];
	        this.services = this.convertValues(source["services"], ServiceStatus);
	        this.aclStatus = source["aclStatus"];
	        this.selinuxMode = source["selinuxMode"];
	        this.firewallBackend = source["firewallBackend"];
	        this.firewallStatus = source["firewallStatus"];
	        this.firewallCommand = source["firewallCommand"];
	        this.privilegeMode = source["privilegeMode"];
	        this.issues = source["issues"];
	        this.warnings = source["warnings"];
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

export namespace networkdrive {
	
	export class Mapping {
	    drive: string;
	    remotePath: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new Mapping(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.drive = source["drive"];
	        this.remotePath = source["remotePath"];
	        this.status = source["status"];
	    }
	}

}

export namespace options {
	
	export class SecondInstanceData {
	    Args: string[];
	    WorkingDirectory: string;
	
	    static createFrom(source: any = {}) {
	        return new SecondInstanceData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Args = source["Args"];
	        this.WorkingDirectory = source["WorkingDirectory"];
	    }
	}

}

export namespace quickmount {
	
	export class CachedShare {
	    name: string;
	    comment?: string;
	    guestOK?: boolean;
	    validUsers?: string;
	    special?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CachedShare(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.comment = source["comment"];
	        this.guestOK = source["guestOK"];
	        this.validUsers = source["validUsers"];
	        this.special = source["special"];
	    }
	}
	export class RecentMount {
	    profileId?: string;
	    profileName?: string;
	    host: string;
	    shareName: string;
	    driveLetter?: string;
	    username?: string;
	    guest?: boolean;
	    // Go type: time
	    lastUsedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new RecentMount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.profileName = source["profileName"];
	        this.host = source["host"];
	        this.shareName = source["shareName"];
	        this.driveLetter = source["driveLetter"];
	        this.username = source["username"];
	        this.guest = source["guest"];
	        this.lastUsedAt = this.convertValues(source["lastUsedAt"], null);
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

export namespace sambaconnections {
	
	export class Connection {
	    username: string;
	    remote_machine: string;
	    hostname: string;
	    connect_time?: string;
	
	    static createFrom(source: any = {}) {
	        return new Connection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.username = source["username"];
	        this.remote_machine = source["remote_machine"];
	        this.hostname = source["hostname"];
	        this.connect_time = source["connect_time"];
	    }
	}

}

export namespace sambagroups {
	
	export class Group {
	    name: string;
	    gid: string;
	    members: string[];
	    description?: string;
	
	    static createFrom(source: any = {}) {
	        return new Group(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.gid = source["gid"];
	        this.members = source["members"];
	        this.description = source["description"];
	    }
	}

}

export namespace sambalogs {
	
	export class Result {
	    source: string;
	    sourceKind?: string;
	    entries: string[];
	    truncated: boolean;
	    clientFiles?: string[];
	    emptyClientFiles?: string[];
	    configuredLogFile?: string;
	    warning?: string;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.sourceKind = source["sourceKind"];
	        this.entries = source["entries"];
	        this.truncated = source["truncated"];
	        this.clientFiles = source["clientFiles"];
	        this.emptyClientFiles = source["emptyClientFiles"];
	        this.configuredLogFile = source["configuredLogFile"];
	        this.warning = source["warning"];
	    }
	}

}

export namespace sambashares {
	
	export class BackupEntry {
	    fileName: string;
	    snapshotId: string;
	    targetName: string;
	    targetPath: string;
	    kind: string;
	    timestamp: string;
	    sizeBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new BackupEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileName = source["fileName"];
	        this.snapshotId = source["snapshotId"];
	        this.targetName = source["targetName"];
	        this.targetPath = source["targetPath"];
	        this.kind = source["kind"];
	        this.timestamp = source["timestamp"];
	        this.sizeBytes = source["sizeBytes"];
	    }
	}
	export class BackupPreview {
	    entry: BackupEntry;
	    backupContent: string;
	    currentContent: string;
	    currentExists: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BackupPreview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entry = this.convertValues(source["entry"], BackupEntry);
	        this.backupContent = source["backupContent"];
	        this.currentContent = source["currentContent"];
	        this.currentExists = source["currentExists"];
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
	export class DirectoryAccessIssue {
	    principal: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new DirectoryAccessIssue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.principal = source["principal"];
	        this.reason = source["reason"];
	    }
	}
	export class DirectoryEntry {
	    name: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new DirectoryEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	    }
	}
	export class DiskUsage {
	    totalBytes: number;
	    usedBytes: number;
	    availableBytes: number;
	    usedPercent: number;
	    mountPoint?: string;
	
	    static createFrom(source: any = {}) {
	        return new DiskUsage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalBytes = source["totalBytes"];
	        this.usedBytes = source["usedBytes"];
	        this.availableBytes = source["availableBytes"];
	        this.usedPercent = source["usedPercent"];
	        this.mountPoint = source["mountPoint"];
	    }
	}
	export class Share {
	    name: string;
	    path: string;
	    comment: string;
	    readOnly: boolean;
	    validUsers: string;
	    special: boolean;
	    available: boolean;
	    hidden: boolean;
	    recycleBin: boolean;
	    recycleDir?: string;
	    recycleExcludeTemp: boolean;
	    hideRecycleDir: boolean;
	    macOS: boolean;
	    timeMachine: boolean;
	    showDotFiles: boolean;
	    blockJunkFiles: boolean;
	    guestOK: boolean;
	    diskUsage?: DiskUsage;
	
	    static createFrom(source: any = {}) {
	        return new Share(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.comment = source["comment"];
	        this.readOnly = source["readOnly"];
	        this.validUsers = source["validUsers"];
	        this.special = source["special"];
	        this.available = source["available"];
	        this.hidden = source["hidden"];
	        this.recycleBin = source["recycleBin"];
	        this.recycleDir = source["recycleDir"];
	        this.recycleExcludeTemp = source["recycleExcludeTemp"];
	        this.hideRecycleDir = source["hideRecycleDir"];
	        this.macOS = source["macOS"];
	        this.timeMachine = source["timeMachine"];
	        this.showDotFiles = source["showDotFiles"];
	        this.blockJunkFiles = source["blockJunkFiles"];
	        this.guestOK = source["guestOK"];
	        this.diskUsage = this.convertValues(source["diskUsage"], DiskUsage);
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
	export class ShareOptions {
	    hidden: boolean;
	    recycleBin: boolean;
	    recycleDir?: string;
	    recycleExcludeTemp: boolean;
	    hideRecycleDir: boolean;
	    macOS: boolean;
	    timeMachine: boolean;
	    showDotFiles: boolean;
	    blockJunkFiles: boolean;
	    guestOK: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ShareOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hidden = source["hidden"];
	        this.recycleBin = source["recycleBin"];
	        this.recycleDir = source["recycleDir"];
	        this.recycleExcludeTemp = source["recycleExcludeTemp"];
	        this.hideRecycleDir = source["hideRecycleDir"];
	        this.macOS = source["macOS"];
	        this.timeMachine = source["timeMachine"];
	        this.showDotFiles = source["showDotFiles"];
	        this.blockJunkFiles = source["blockJunkFiles"];
	        this.guestOK = source["guestOK"];
	    }
	}

}

export namespace sambausers {
	
	export class User {
	    name: string;
	    uid: string;
	    description?: string;
	
	    static createFrom(source: any = {}) {
	        return new User(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.uid = source["uid"];
	        this.description = source["description"];
	    }
	}

}

export namespace serverprofile {
	
	export class Profile {
	    id: string;
	    name: string;
	    host: string;
	    port: number;
	    username: string;
	    useSshAgent?: boolean;
	    keyPath?: string;
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.username = source["username"];
	        this.useSshAgent = source["useSshAgent"];
	        this.keyPath = source["keyPath"];
	    }
	}

}

export namespace serversettings {
	
	export class ShareDefaults {
	    hidden: boolean;
	    recycleBin: boolean;
	    recycleDir?: string;
	    recycleExcludeTemp: boolean;
	    hideRecycleDir: boolean;
	    macOS: boolean;
	    timeMachine: boolean;
	    showDotFiles: boolean;
	    blockJunkFiles: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ShareDefaults(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hidden = source["hidden"];
	        this.recycleBin = source["recycleBin"];
	        this.recycleDir = source["recycleDir"];
	        this.recycleExcludeTemp = source["recycleExcludeTemp"];
	        this.hideRecycleDir = source["hideRecycleDir"];
	        this.macOS = source["macOS"];
	        this.timeMachine = source["timeMachine"];
	        this.showDotFiles = source["showDotFiles"];
	        this.blockJunkFiles = source["blockJunkFiles"];
	    }
	}
	export class Settings {
	    profileId: string;
	    logLines: number;
	    backupRetentionDays: number;
	    groupDescriptions?: Record<string, string>;
	    shareDefaults?: ShareDefaults;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profileId = source["profileId"];
	        this.logLines = source["logLines"];
	        this.backupRetentionDays = source["backupRetentionDays"];
	        this.groupDescriptions = source["groupDescriptions"];
	        this.shareDefaults = this.convertValues(source["shareDefaults"], ShareDefaults);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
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

export namespace sshclient {
	
	export class AgentKey {
	    type: string;
	    fingerprint: string;
	    comment?: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentKey(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.fingerprint = source["fingerprint"];
	        this.comment = source["comment"];
	    }
	}
	export class AgentStatus {
	    available: boolean;
	    source?: string;
	    keyCount: number;
	    keys: AgentKey[];
	
	    static createFrom(source: any = {}) {
	        return new AgentStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.source = source["source"];
	        this.keyCount = source["keyCount"];
	        this.keys = this.convertValues(source["keys"], AgentKey);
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
	export class Auth {
	    method: string;
	    password?: string;
	    privateKeyPath?: string;
	    privateKeyPassphrase?: string;
	
	    static createFrom(source: any = {}) {
	        return new Auth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.method = source["method"];
	        this.password = source["password"];
	        this.privateKeyPath = source["privateKeyPath"];
	        this.privateKeyPassphrase = source["privateKeyPassphrase"];
	    }
	}
	export class ConnectResult {
	    connected: boolean;
	    requiresTrust: boolean;
	    hostKeyChanged?: boolean;
	    requiresPassphrase: boolean;
	    fingerprint?: string;
	    previousFingerprints?: string[];
	    publicKey?: string;
	
	    static createFrom(source: any = {}) {
	        return new ConnectResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.requiresTrust = source["requiresTrust"];
	        this.hostKeyChanged = source["hostKeyChanged"];
	        this.requiresPassphrase = source["requiresPassphrase"];
	        this.fingerprint = source["fingerprint"];
	        this.previousFingerprints = source["previousFingerprints"];
	        this.publicKey = source["publicKey"];
	    }
	}

}

export namespace updater {
	
	export class Status {
	    currentVersion: string;
	    latestVersion?: string;
	    updateAvailable: boolean;
	    downloaded: boolean;
	    installerPath?: string;
	    releaseUrl?: string;
	    releaseNotes?: string;
	    assetName?: string;
	    assetUrl?: string;
	    expectedSha256?: string;
	    mockMode?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.updateAvailable = source["updateAvailable"];
	        this.downloaded = source["downloaded"];
	        this.installerPath = source["installerPath"];
	        this.releaseUrl = source["releaseUrl"];
	        this.releaseNotes = source["releaseNotes"];
	        this.assetName = source["assetName"];
	        this.assetUrl = source["assetUrl"];
	        this.expectedSha256 = source["expectedSha256"];
	        this.mockMode = source["mockMode"];
	    }
	}

}

