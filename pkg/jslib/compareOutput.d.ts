import { Component } from "./component";

declare module "./builder" {
    export interface Builder {
        /**
         * Compares every generated output file with an expected directory after output
         * is written and before cluster apply. Fails on added, removed, or changed files.
         */
        compareOutput(options: compareOutput.Options): Component;
    }
}

export declare namespace compareOutput {
    export const componentType: string;

    export interface Replacement {
        /** Go regular expression applied to actual relative paths and file contents. */
        pattern: string;

        /** Replacement text; supports $1 capture references. */
        replacement: string;
    }

    export class Options {
        /** Baseline directory inside the main script directory; must not overlap outputPath. */
        expectedPath: string;

        /** Explicitly replace the baseline. Requires --allow-write for baselines outside output. Defaults to false. */
        updateExpected?: boolean;

        /** Applied in order to actual paths and contents; output files are left unchanged. */
        replacements?: Replacement[];
    }
}
