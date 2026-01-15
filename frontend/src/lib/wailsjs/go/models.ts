export namespace converters {
	
	export class ConverterInfo {
	    name: string;
	    displayName: string;
	    supportedTypes: string[];
	    available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ConverterInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.displayName = source["displayName"];
	        this.supportedTypes = source["supportedTypes"];
	        this.available = source["available"];
	    }
	}
	export class FileTypePreference {
	    fileType: string;
	    selectedConverter: string;
	    availableConverters: ConverterInfo[];
	
	    static createFrom(source: any = {}) {
	        return new FileTypePreference(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileType = source["fileType"];
	        this.selectedConverter = source["selectedConverter"];
	        this.availableConverters = this.convertValues(source["availableConverters"], ConverterInfo);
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

export namespace printer {
	
	export class PrinterRect {
	    Left: number;
	    Top: number;
	    Right: number;
	    Bottom: number;
	
	    static createFrom(source: any = {}) {
	        return new PrinterRect(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Left = source["Left"];
	        this.Top = source["Top"];
	        this.Right = source["Right"];
	        this.Bottom = source["Bottom"];
	    }
	}
	export class PrinterSize {
	    Width: number;
	    Height: number;
	
	    static createFrom(source: any = {}) {
	        return new PrinterSize(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Width = source["Width"];
	        this.Height = source["Height"];
	    }
	}
	export class PrinterFormInfo {
	    Flags: number;
	    Name: string;
	    Size: PrinterSize;
	    ImageableArea: PrinterRect;
	
	    static createFrom(source: any = {}) {
	        return new PrinterFormInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Flags = source["Flags"];
	        this.Name = source["Name"];
	        this.Size = this.convertValues(source["Size"], PrinterSize);
	        this.ImageableArea = this.convertValues(source["ImageableArea"], PrinterRect);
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
	export class PrinterJobInfo {
	    JobID: number;
	    UserMachineName: string;
	    UserName: string;
	    DocumentName: string;
	    DataType: string;
	    Status: string;
	    StatusCode: number;
	    Priority: number;
	    Position: number;
	    TotalPages: number;
	    PagesPrinted: number;
	    Submitted: string;
	
	    static createFrom(source: any = {}) {
	        return new PrinterJobInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.JobID = source["JobID"];
	        this.UserMachineName = source["UserMachineName"];
	        this.UserName = source["UserName"];
	        this.DocumentName = source["DocumentName"];
	        this.DataType = source["DataType"];
	        this.Status = source["Status"];
	        this.StatusCode = source["StatusCode"];
	        this.Priority = source["Priority"];
	        this.Position = source["Position"];
	        this.TotalPages = source["TotalPages"];
	        this.PagesPrinted = source["PagesPrinted"];
	        this.Submitted = source["Submitted"];
	    }
	}
	

}

export namespace queue {
	
	export class FileItem {
	    id: string;
	    filename: string;
	    path: string;
	    type: string;
	    status: string;
	    copies: number;
	    pageRange: string;
	    size: string;
	    editDate: string;
	
	    static createFrom(source: any = {}) {
	        return new FileItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.filename = source["filename"];
	        this.path = source["path"];
	        this.type = source["type"];
	        this.status = source["status"];
	        this.copies = source["copies"];
	        this.pageRange = source["pageRange"];
	        this.size = source["size"];
	        this.editDate = source["editDate"];
	    }
	}

}

