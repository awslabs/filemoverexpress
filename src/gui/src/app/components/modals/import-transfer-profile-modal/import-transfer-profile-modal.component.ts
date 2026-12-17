import {
    ChangeDetectionStrategy,
    Component,
    ElementRef,
    inject,
    viewChild,
} from '@angular/core';
import {
    MatDialogActions,
    MatDialogContent,
    MatDialogRef,
    MatDialogTitle,
} from '@angular/material/dialog';
import { ButtonComponent } from '@primitives/buttons/button/button.component';
import { FmeClientService } from '@services/fme-client/fme-client.service';
import { NotificationsService } from '@services/notifications/notifications.service';

const MAX_IMPORT_BYTES = 1024 * 1024;
const SUPPORTED_EXTENSIONS = ['yaml',
    'yml',
    'fmeprofile'];

@Component({
    selector: 'fme-import-transfer-profile-modal',
    templateUrl: './import-transfer-profile-modal.component.html',
    styleUrls: ['./import-transfer-profile-modal.component.scss'],
    changeDetection: ChangeDetectionStrategy.Eager,
    imports: [
        MatDialogTitle,
        MatDialogContent,
        MatDialogActions,
        ButtonComponent,
    ],
})
export class ImportTransferProfileModalComponent {
    private readonly dialogRef =
        inject<MatDialogRef<ImportTransferProfileModalComponent>>(MatDialogRef);
    private readonly fmeClient = inject(FmeClientService);
    private readonly notifications = inject(NotificationsService);
    protected readonly fileInput =
        viewChild<ElementRef<HTMLInputElement>>('fileInput');

    protected fileName = '';
    protected importing = false;
    protected conflicts: string[] = [];
    private contents = '';

    cancel() {
        return () => this.dialogRef.close([]);
    }

    chooseFile() {
        return () => this.fileInput()?.nativeElement.click();
    }

    async fileSelected(event: Event): Promise<void> {
        const input = event.target as HTMLInputElement;
        const file = input.files?.[0];
        input.value = '';
        if (!file) {
            return;
        }

        const extension = file.name.split('.').pop()?.toLowerCase() ?? '';
        if (!SUPPORTED_EXTENSIONS.includes(extension)) {
            this.notifications.warning(
                'Choose a .yaml, .yml, or .fmeprofile transfer profile file.',
            );
            return;
        }
        if (file.size > MAX_IMPORT_BYTES) {
            this.notifications.warning(
                'The selected transfer profile file is too large.',
            );
            return;
        }

        this.fileName = file.name;
        this.contents = await file.text();
        this.import([]);
    }

    replace() {
        return () => this.import(this.conflicts);
    }

    private import(overwriteProfiles: string[]): void {
        this.importing = true;
        this.fmeClient
            .importTransferProfiles(this.contents, overwriteProfiles)
            .subscribe({
                next: (response) => {
                    this.importing = false;
                    if (response.success) {
                        this.notifications.success(response.message);
                        this.dialogRef.close(response.importedProfiles);
                        return;
                    }
                    if (response.conflicts.length) {
                        this.conflicts = [...response.conflicts];
                        return;
                    }
                    this.notifications.warning(response.message);
                },
                error: (error) => {
                    this.importing = false;
                    this.notifications.warning(
                        `Unable to import transfer profile: ${error}`,
                    );
                },
            });
    }
}
