import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MatDialogRef } from '@angular/material/dialog';
import { of } from 'rxjs';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { FmeClientService } from '@services/fme-client/fme-client.service';
import { NotificationsService } from '@services/notifications/notifications.service';
import { ImportTransferProfileModalComponent } from './import-transfer-profile-modal.component';

describe('ImportTransferProfileModalComponent', () => {
    let component: ImportTransferProfileModalComponent;
    let fixture: ComponentFixture<ImportTransferProfileModalComponent>;
    let fmeClient: { importTransferProfiles: ReturnType<typeof vi.fn> };
    let dialogClose: ReturnType<typeof vi.fn>;

    beforeEach(() => {
        fmeClient = { importTransferProfiles: vi.fn() };
        dialogClose = vi.fn();
        TestBed.configureTestingModule({
            providers: [
                { provide: FmeClientService, useValue: fmeClient },
                {
                    provide: NotificationsService,
                    useValue: { success: vi.fn(), warning: vi.fn() },
                },
                { provide: MatDialogRef, useValue: { close: dialogClose } },
            ],
        });
        fixture = TestBed.createComponent(ImportTransferProfileModalComponent);
        component = fixture.componentInstance;
        fixture.detectChanges();
    });

    it('imports a supported profile and closes with imported names', async () => {
        fmeClient.importTransferProfiles.mockReturnValue(
            of({
                success: true,
                message: 'Imported',
                importedProfiles: ['studio'],
                conflicts: [],
            }),
        );
        const file = new File(['version: 1'], 'studio.fmeprofile');

        await component.fileSelected({
            target: { files: [file], value: 'studio.fmeprofile' },
        } as unknown as Event);

        expect(fmeClient.importTransferProfiles).toHaveBeenCalledWith(
            'version: 1',
            [],
        );
        expect(dialogClose).toHaveBeenCalledWith(['studio']);
    });

    it('requires explicit overwrite confirmation for profile conflicts', async () => {
        fmeClient.importTransferProfiles.mockReturnValueOnce(
            of({
                success: false,
                message: 'Conflict',
                importedProfiles: [],
                conflicts: ['studio'],
            }),
        );
        const file = new File(['version: 1'], 'studio.yaml');

        await component.fileSelected({
            target: { files: [file], value: 'studio.yaml' },
        } as unknown as Event);
        expect(dialogClose).not.toHaveBeenCalled();
        expect(
            (component as unknown as { conflicts: string[] }).conflicts,
        ).toEqual(['studio']);

        fmeClient.importTransferProfiles.mockReturnValueOnce(
            of({
                success: true,
                message: 'Imported',
                importedProfiles: ['studio'],
                conflicts: [],
            }),
        );
        component.replace()();

        expect(fmeClient.importTransferProfiles).toHaveBeenLastCalledWith(
            'version: 1',
            ['studio'],
        );
        expect(dialogClose).toHaveBeenCalledWith(['studio']);
    });
});
