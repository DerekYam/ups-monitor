export namespace api {
	
	export class AlertPage {
	    alerts: repository.AlertEvent[];
	    total: number;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new AlertPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.alerts = this.convertValues(source["alerts"], repository.AlertEvent);
	        this.total = source["total"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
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
	export class DashboardResponse {
	    status?: protocol.UPSStatus;
	    activeAlerts: repository.AlertEvent[];
	    recentEvents: repository.AlertEvent[];
	    connected: boolean;
	    portName: string;
	    protocolType: string;
	    autoDetected: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DashboardResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = this.convertValues(source["status"], protocol.UPSStatus);
	        this.activeAlerts = this.convertValues(source["activeAlerts"], repository.AlertEvent);
	        this.recentEvents = this.convertValues(source["recentEvents"], repository.AlertEvent);
	        this.connected = source["connected"];
	        this.portName = source["portName"];
	        this.protocolType = source["protocolType"];
	        this.autoDetected = source["autoDetected"];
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

export namespace protocol {
	
	export class UPSStatus {
	    // Go type: time
	    timestamp: any;
	    inputVoltage: number;
	    outputVoltage: number;
	    outputPower: number;
	    loadPercent: number;
	    inputFreq: number;
	    batteryVoltage: number;
	    temperature: number;
	    capacity: number;
	    utilityFail: boolean;
	    batteryLow: boolean;
	    bypassActive: boolean;
	    upsFailed: boolean;
	    upstype: boolean;
	    testInProgress: boolean;
	    shutdownActive: boolean;
	    beeperOn: boolean;
	    lineStatus: number;
	    batteryStatus: number;
	    isCharging: boolean;
	    manufacturer: string;
	    model: string;
	    version: string;
	    ratedVoltage: number;
	    ratedFrequency: number;
	    ratedBattVoltage: number;
	    ratedCurrent: number;
	    ratedPowerVA: number;
	
	    static createFrom(source: any = {}) {
	        return new UPSStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.inputVoltage = source["inputVoltage"];
	        this.outputVoltage = source["outputVoltage"];
	        this.outputPower = source["outputPower"];
	        this.loadPercent = source["loadPercent"];
	        this.inputFreq = source["inputFreq"];
	        this.batteryVoltage = source["batteryVoltage"];
	        this.temperature = source["temperature"];
	        this.capacity = source["capacity"];
	        this.utilityFail = source["utilityFail"];
	        this.batteryLow = source["batteryLow"];
	        this.bypassActive = source["bypassActive"];
	        this.upsFailed = source["upsFailed"];
	        this.upstype = source["upstype"];
	        this.testInProgress = source["testInProgress"];
	        this.shutdownActive = source["shutdownActive"];
	        this.beeperOn = source["beeperOn"];
	        this.lineStatus = source["lineStatus"];
	        this.batteryStatus = source["batteryStatus"];
	        this.isCharging = source["isCharging"];
	        this.manufacturer = source["manufacturer"];
	        this.model = source["model"];
	        this.version = source["version"];
	        this.ratedVoltage = source["ratedVoltage"];
	        this.ratedFrequency = source["ratedFrequency"];
	        this.ratedBattVoltage = source["ratedBattVoltage"];
	        this.ratedCurrent = source["ratedCurrent"];
	        this.ratedPowerVA = source["ratedPowerVA"];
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

export namespace repository {
	
	export class AlertEvent {
	    id: number;
	    // Go type: time
	    timestamp: any;
	    level: string;
	    code: string;
	    message: string;
	    resolved: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AlertEvent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = this.convertValues(source["timestamp"], null);
	        this.level = source["level"];
	        this.code = source["code"];
	        this.message = source["message"];
	        this.resolved = source["resolved"];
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

