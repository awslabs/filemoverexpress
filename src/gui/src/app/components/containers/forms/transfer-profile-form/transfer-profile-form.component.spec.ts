import { describe, it, expect, beforeEach, vi } from 'vitest';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ElementRef } from '@angular/core';
import { TransferProfileFormComponent } from './transfer-profile-form.component';
import { AppState } from '@app/state';
import { MatExpansionModule } from '@angular/material/expansion';
import { MatDialog, MatDialogModule } from '@angular/material/dialog';
import { ReactiveFormsModule } from '@angular/forms';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatSlideToggleModule } from '@angular/material/slide-toggle';
import { MatTooltipModule } from '@angular/material/tooltip';
import { MatChipsModule } from '@angular/material/chips';
import { MatSnackBarModule } from '@angular/material/snack-bar';
import { StoreModule } from '@ngrx/store';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { provideMockStore } from '@ngrx/store/testing';
import { initialTestState } from '@state/test.state';
import { MatAutocompleteModule } from '@angular/material/autocomplete';
import { FmeClientService } from '@services/fme-client/fme-client.service';

describe('TransferProfileFormComponent', () => {
    let component: TransferProfileFormComponent;
    let fixture: ComponentFixture<TransferProfileFormComponent>;

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            imports: [
                MatExpansionModule,
                MatDialogModule,
                ReactiveFormsModule,
                MatInputModule,
                MatSelectModule,
                MatFormFieldModule,
                MatSlideToggleModule,
                MatTooltipModule,
                MatChipsModule,
                MatSnackBarModule,
                StoreModule,
                MatAutocompleteModule,
            ],
            providers: [
                MatDialog,
                MatBottomSheet,
                FmeClientService,
                provideMockStore<AppState>({initialState: initialTestState}),
            ],
        })
            .compileComponents();
    });

    beforeEach(() => {
        fixture = TestBed.createComponent(TransferProfileFormComponent);
        component = fixture.componentInstance;
        fixture.detectChanges();
    });

    it('should create', () => {
        expect(component).toBeTruthy();
    });

    it('should default auth method to aws-profile', () => {
        const authMethod = component.transferProfileForm.get('authMethod');
        expect(authMethod?.value).toBe('aws-profile');
    });

    it('should not require OIDC fields when auth method is aws-profile', () => {
        const issuerUrl = component.transferProfileForm.get('oidcIssuerUrl');
        const clientId = component.transferProfileForm.get('oidcClientId');
        const roleArn = component.transferProfileForm.get('oidcRoleArn');

        issuerUrl?.setValue('');
        clientId?.setValue('');
        roleArn?.setValue('');

        expect(issuerUrl?.valid).toBe(true);
        expect(clientId?.valid).toBe(true);
        expect(roleArn?.valid).toBe(true);
    });

    it('should require OIDC fields when auth method is oidc', () => {
        const authMethod = component.transferProfileForm.get('authMethod');
        authMethod?.setValue('oidc');

        const issuerUrl = component.transferProfileForm.get('oidcIssuerUrl');
        const clientId = component.transferProfileForm.get('oidcClientId');
        const roleArn = component.transferProfileForm.get('oidcRoleArn');

        issuerUrl?.setValue('');
        clientId?.setValue('');
        roleArn?.setValue('');

        expect(issuerUrl?.hasError('required')).toBe(true);
        expect(clientId?.hasError('required')).toBe(true);
        expect(roleArn?.hasError('required')).toBe(true);
    });

    it('should clear OIDC validation errors when switching back to aws-profile', () => {
        const authMethod = component.transferProfileForm.get('authMethod');
        authMethod?.setValue('oidc');

        const issuerUrl = component.transferProfileForm.get('oidcIssuerUrl');
        issuerUrl?.setValue('');
        expect(issuerUrl?.hasError('required')).toBe(true);

        authMethod?.setValue('aws-profile');
        expect(issuerUrl?.hasError('required')).toBe(false);
        expect(issuerUrl?.valid).toBe(true);
    });

    it('should have default scopes value', () => {
        const scopes = component.transferProfileForm.get('oidcScopes');
        expect(scopes?.value).toBe('openid, email, profile, offline_access');
    });

    it('should have persist session defaulted to false', () => {
        const persist = component.transferProfileForm.get('oidcPersistSession');
        expect(persist?.value).toBe(false);
    });

    it('should have session duration defaulted to 0', () => {
        const duration = component.transferProfileForm.get('oidcSessionDurationSeconds');
        expect(duration?.value).toBe(0);
    });

    it('should show redirect URI hint when auth method is oidc', () => {
        const authMethod = component.transferProfileForm.get('authMethod');
        authMethod?.setValue('oidc');
        fixture.detectChanges();

        const hint = fixture.nativeElement.querySelector('.redirect-uri-hint');
        expect(hint).toBeTruthy();
        expect(hint.textContent).toContain('127.0.0.1:9876/callback');
        expect(hint.textContent).toContain('127.0.0.1:9877/callback');
        expect(hint.textContent).toContain('127.0.0.1:9878/callback');
    });

    it('should not show redirect URI hint when auth method is aws-profile', () => {
        const authMethod = component.transferProfileForm.get('authMethod');
        authMethod?.setValue('aws-profile');
        fixture.detectChanges();

        const hint = fixture.nativeElement.querySelector('.redirect-uri-hint');
        expect(hint).toBeNull();
    });

    describe('getOriginalHint', () => {
        it('strips the appended extended-hint span', () => {
            const withExtended = 'Base hint.<span class="extended-hint"> extra</span>';
            expect(component.getOriginalHint(withExtended)).toBe('Base hint.');
        });

        it('returns the message unchanged when there is no extended hint', () => {
            expect(component.getOriginalHint('Just the base hint.')).toBe('Just the base hint.');
        });
    });

    describe('bucket hint escaping (sink)', () => {
        it('escapes a pasted value instead of injecting markup into the hint', () => {
            // ClipboardEvent is not defined in the headless test env; the component's
            // `event instanceof ClipboardEvent` needs it to exist, so stub it here.
            const g = globalThis as { ClipboardEvent?: unknown };
            const original = g.ClipboardEvent;
            class StubClipboardEvent extends Event {}
            g.ClipboardEvent = StubClipboardEvent;
            try {
                const el = document.createElement('div');
                el.innerHTML = 'Base hint.';
                (component as unknown as { bucketHint: ElementRef }).bucketHint = new ElementRef(el);

                component.setBucketValueAndHint('s3://bucket/<img src=x onerror=alert(1)>', new StubClipboardEvent('paste'));

                expect(el.querySelector('img')).toBeNull();
                expect(el.innerHTML).toContain('&lt;img');
            } finally {
                g.ClipboardEvent = original;
            }
        });
    });

    describe('getBucketError', () => {
        it('returns empty when the bucket control has no errors', () => {
            component.transferProfileForm.controls['bucket'].setValue('valid-bucket');
            expect(component.getBucketError()).toBe('');
        });

        it('maps a bucketURI error to the leading-s3 message', () => {
            component.transferProfileForm.controls['bucket'].setErrors({bucketURI: true});
            expect(component.getBucketError()).toContain('s3://');
        });

        it('maps an invalidPrefix error to the prefix message', () => {
            component.transferProfileForm.controls['bucket'].setErrors({invalidPrefix: 'xn--'});
            expect(component.getBucketError()).toContain('xn--');
        });
    });

    describe('file-order chips', () => {
        it('adds a chip and clears the input', () => {
            component.transferProfileForm.controls['fileOrder'].setValue([]);
            const clear = vi.fn();
            component.addFileOrderChip({value: '.mov', chipInput: {clear}} as never);
            expect(component.transferProfileForm.controls['fileOrder'].value).toEqual(['.mov']);
            expect(clear).toHaveBeenCalled();
        });

        it('ignores an empty chip value', () => {
            component.transferProfileForm.controls['fileOrder'].setValue(['.mov']);
            component.addFileOrderChip({value: ''} as never);
            expect(component.transferProfileForm.controls['fileOrder'].value).toEqual(['.mov']);
        });

        it('removes a chip by extension', () => {
            component.transferProfileForm.controls['fileOrder'].setValue(['.mov', '.mxf']);
            component.removeFileOrderChip('.mov');
            expect(component.transferProfileForm.controls['fileOrder'].value).toEqual(['.mxf']);
        });

        it('reports invalid extensions in the file-order error string', () => {
            component.transferProfileForm.controls['fileOrder'].setValue(['not a valid ext!']);
            expect(component.getFileOrderErrors()).toContain('Invalid extensions');
        });
    });
});
