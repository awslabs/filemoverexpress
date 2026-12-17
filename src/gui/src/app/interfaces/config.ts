import * as proto from '@gen/es/fme/v1/config_pb';
import { NotificationPreset } from '@gen/es/fme/v1/notifications_pb';

export type FmeConfigSection =
    proto.GeneralSettings
    | proto.LoggingSettings
    | proto.ReportsSettings
    | proto.Protocols
    | proto.UploadHotFolderSettings[]
    | undefined;

export interface FmeConfig {
    general: ConfigGeneral;
    logging: ConfigLogging;
    reports: ConfigReports;
    protocols: ConfigProtocols;
    uploadHotFolders: ConfigHotFolders[];
    // Webhook notification settings are managed by their own RPCs (not this form), but
    // the whole-config save must carry them through unchanged. Modeled as a plain TS
    // type (mapped to/from the protobuf message by the Notifications class) rather than
    // holding the raw gRPC message here.
    notifications?: Notifications;
    revision?: string;
}

export interface Notifications {
    destinations: NotificationDestination[];
    notifyAllTransfers: boolean;
}

export interface NotificationDestination {
    name: string;
    preset: NotificationPreset;
    notifyOnFinish: boolean;
    notifyOnFailure: boolean;
    isDefault: boolean;
    // Read-only hints from the daemon. The webhook URL itself is a secret and is never
    // carried here: hasUrl reports whether one is on file, urlHint is a display tail.
    hasUrl: boolean;
    urlHint: string;
}

export interface ConfigGeneral {
    noSleep: boolean;
    retryCount: number;
    maxActiveTransfers: number;
    autoMaxActiveTransfers: boolean;
    maxActiveChecksums: number;
    targetBandwidth: number;
    // Set in the daemon's config file, not in the Settings form. Modeled so a whole-config
    // save carries them through instead of resetting them to zero.
    maxConnectionsPerHost: number;
    sendBufferBytes: number;
    adaptiveConcurrency: boolean;
}

export interface ConfigHotFolders {
    name: string;
    enabled: boolean;
    localSourceFolder: string;
    remoteConfigurations: HotFolderTransferConfigurations[];
    // Set in the daemon's config file and not shown in the hot-folder form, but carried
    // through saves (and renames) by a hidden form control.
    forceInitialUpload: boolean;
}

export interface HotFolderTransferConfigurations {
    remoteConfigurationName: string;
    s3DestinationFolder: string;
}

export interface ConfigLogging {
    directory: string;
    severity: string;
    maxSize: number;
    maxAge: number;
    compress: boolean;
}

export interface ConfigReports {
    directory: string;
}

export interface ConfigProtocols {
    s3: ConfigS3;
}

export interface ConfigS3 {
    transferProfiles: Record<string, ConfigTransferProfile>;
}

export interface ConfigTransferProfile {
    name: string;
    bucket: string;
    region: string;
    profile: string;
    accelerated: boolean;
    fileOrder: string[];
    enableMetadataFilter: boolean;
    blockUploadOnVerifyFailure: boolean;
    storageClass: string;
    paths: Paths;
    chunkSize: number;
    threads: number;
    maxAge: string;
    filter: string;
    checksums: Checksums;
    autoTuning: boolean;
    endpoint: string;
    authMethod?: string;
    oidcIssuerUrl?: string;
    oidcClientId?: string;
    oidcRoleArn?: string;
    oidcScopes?: string;
    oidcSessionDurationSeconds?: number;
    oidcPersistSession?: boolean;
    oidcCustomCaBundle?: string;
    accessKeyId?: string;
    hasSecretAccessKey?: boolean;
}

export interface Paths {
    local: string;
    remote: string;
}

export interface Checksums {
    enabled: boolean;
    algorithm: string;
}
