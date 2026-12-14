import { Document } from "./document";

/** Parses the given text as an object. */
export declare function parse(yaml: string): Object;

/** Parses the given text as a {@link Document}. */
export declare function parseDocument(yaml: string): Document;

/** Parses the given text as an array of {@link Document}s. */
export declare function parseDocuments(yaml: string): Document[];

/** Normalized Docker-style image reference. */
export interface ImageReference {
    /** Registry hostname, including its port when present. Defaults to `docker.io`. */
    registry: string;

    /** Repository path without the registry. Docker Hub official images use the `library/` prefix. */
    repository: string;

    /** Image tag. Defaults to `latest` when neither a tag nor digest is supplied; otherwise empty if absent. */
    tag: string;

    /** Digest including its algorithm, such as `sha256:...`. Empty when absent. */
    digest: string;
}

/**
 * Parses a Docker-style image reference, normalizing Docker Hub names and default tags.
 * Preserves both tag and digest when supplied together. Throws for invalid references.
 */
export declare function parseImage(image: string): ImageReference;
