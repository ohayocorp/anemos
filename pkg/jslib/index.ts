export * from '@ohayocorp/anemos/apply';
export * from '@ohayocorp/anemos/buildContext';
export * from '@ohayocorp/anemos/builder';
export * from '@ohayocorp/anemos/builderOptions';
export * from '@ohayocorp/anemos/compareOutput';
export * from '@ohayocorp/anemos/component';
export * from '@ohayocorp/anemos/deleteOutputDirectory';
export * from '@ohayocorp/anemos/diagnostic';
export * as diagnostics from '@ohayocorp/anemos/diagnostics';
export * from '@ohayocorp/anemos/document';
export * from '@ohayocorp/anemos/documentGroup';
export * as environmentType from '@ohayocorp/anemos/environmentType';
export * from '@ohayocorp/anemos/file';
export * from '@ohayocorp/anemos/helm';
export * as k8s from '@ohayocorp/anemos/k8s';
export * as kubernetesDistribution from '@ohayocorp/anemos/kubernetesDistribution';
export * from '@ohayocorp/anemos/kubernetesResourceInfo';
export * from '@ohayocorp/anemos/parsing';
export * from '@ohayocorp/anemos/provisioner';
export * from '@ohayocorp/anemos/quantity';
export * from '@ohayocorp/anemos/report';
export * from '@ohayocorp/anemos/reportDiagnostics';
export * as reports from '@ohayocorp/anemos/reports';
export * from '@ohayocorp/anemos/serialization';
export * from '@ohayocorp/anemos/step';
export * as steps from '@ohayocorp/anemos/steps';
export * from '@ohayocorp/anemos/stringExtensions';
export * from '@ohayocorp/anemos/uuid';
export * from '@ohayocorp/anemos/writeDocuments';
export * from '@ohayocorp/anemos/writeReports';

export * from '@ohayocorp/anemos/documentExtensions';
export * from '@ohayocorp/anemos/components';

declare global {
    interface Console {
        log(...data: any[]): void;
    }

    interface Process {
        argv: string[];

        env: {
            [key: string]: string | undefined;
        };

        chdir(directory: string): void;
        cwd(): string;
    }

    var console: Console;
    var process: Process;

    function require(module: string): any;
}