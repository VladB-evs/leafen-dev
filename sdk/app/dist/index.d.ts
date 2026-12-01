import type { ConnectOptions, LeafenApp } from "./types";
export type * from "./types";
/** A call Leafen refused or that failed: `code` is Leafen's error code when it gave one. */
export declare class LeafenError extends Error {
    readonly code: string;
    constructor(text: string);
}
/** Connects to Leafen from the app's frame. */
export declare function connect(options?: ConnectOptions): Promise<LeafenApp>;
