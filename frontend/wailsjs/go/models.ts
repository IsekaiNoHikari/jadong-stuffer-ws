export namespace recorder {
	
	export class StartOptions {
	    OutputPath: string;
	    FPS: number;
	    WithAudio: boolean;
	    AudioDevice: string;
	    FFmpegPath: string;
	    Region: string;
	
	    static createFrom(source: any = {}) {
	        return new StartOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.OutputPath = source["OutputPath"];
	        this.FPS = source["FPS"];
	        this.WithAudio = source["WithAudio"];
	        this.AudioDevice = source["AudioDevice"];
	        this.FFmpegPath = source["FFmpegPath"];
	        this.Region = source["Region"];
	    }
	}

}

