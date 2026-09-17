import { ComponentFixture, TestBed, fakeAsync, tick, waitForAsync, flush } from '@angular/core/testing'
import { By } from '@angular/platform-browser'

import { provideNoopAnimations } from '@angular/platform-browser/animations'
import { MessageService } from '@openng/optimus-ui/api'
import { provideHttpClientTesting } from '@angular/common/http/testing'
import { SettingsPageComponent } from './settings-page.component'
import { SettingsService } from '../backend/api/api'
import { BreadcrumbsComponent } from '../breadcrumbs/breadcrumbs.component'
import { HelpTipComponent } from '../help-tip/help-tip.component'
import { ActivatedRoute, provideRouter } from '@angular/router'
import { of, throwError } from 'rxjs'
import { provideHttpClient, withInterceptorsFromDi } from '@angular/common/http'
import { AuthService } from '../auth.service'
import { SettingService } from '../setting.service'

describe('SettingsPageComponent', () => {
    let component: SettingsPageComponent
    let fixture: ComponentFixture<SettingsPageComponent>
    let settingsApi: SettingsService
    let messageService: MessageService
    let authService: AuthService

    beforeEach(waitForAsync(() => {
        TestBed.configureTestingModule({
            providers: [
                SettingsService,
                MessageService,
                {
                    provide: ActivatedRoute,
                    useValue: {},
                },
                provideHttpClient(withInterceptorsFromDi()),
                provideHttpClientTesting(),
                provideNoopAnimations(),
                provideRouter([]),
            ],
        }).compileComponents()
    }))

    beforeEach(() => {
        fixture = TestBed.createComponent(SettingsPageComponent)
        component = fixture.componentInstance
        settingsApi = fixture.debugElement.injector.get(SettingsService)
        messageService = fixture.debugElement.injector.get(MessageService)
        authService = fixture.debugElement.injector.get(AuthService)
        spyOn(authService, 'superAdmin').and.returnValue(true)
        fixture.detectChanges()
    })

    it('should create', () => {
        expect(component).toBeTruthy()
        expect(component.settingsForm.get('statePullerInterval')?.value).toBe(0)
        expect(component.settingsForm.get('bind9StatsPullerInterval')?.value).toBe(0)
        expect(component.settingsForm.get('grafanaUrl')?.value).toBe('')
        expect(component.settingsForm.get('grafanaDhcp4DashboardId')?.value).toBe('hRf18FvWz')
        expect(component.settingsForm.get('grafanaDhcp6DashboardId')?.value).toBe('AQPHKJUGz')
        expect(component.settingsForm.get('keaHostsPullerInterval')?.value).toBe(0)
        expect(component.settingsForm.get('keaStatsPullerInterval')?.value).toBe(0)
        expect(component.settingsForm.get('keaStatusPullerInterval')?.value).toBe(0)
        expect(component.settingsForm.get('enableMachineRegistration')?.value).toBeFalse()
        expect(component.settingsForm.get('enableOnlineSoftwareVersions')?.value).toBeFalse()
    })

    it('should have breadcrumbs', () => {
        const breadcrumbsElement = fixture.debugElement.query(By.directive(BreadcrumbsComponent))
        expect(breadcrumbsElement).not.toBeNull()
        const breadcrumbsComponent = breadcrumbsElement.componentInstance as BreadcrumbsComponent
        expect(breadcrumbsComponent).not.toBeNull()
        expect(breadcrumbsComponent.items).toHaveSize(2)
        expect(breadcrumbsComponent.items[0].label).toEqual('Configuration')
        expect(breadcrumbsComponent.items[1].label).toEqual('Settings')
    })

    it('should contain the help tip', () => {
        const helptipElement = fixture.debugElement.query(By.directive(HelpTipComponent))
        expect(helptipElement).not.toBeNull()
        const helptipComponent = helptipElement.componentInstance as HelpTipComponent
        expect(helptipComponent).not.toBeNull()
        expect(helptipComponent.subject()).toBe('this page')
    })

    it('should init the form', fakeAsync(() => {
        const settings: any = {
            statePullerInterval: 28,
            bind9StatsPullerInterval: 29,
            grafanaUrl: 'http://localhost:1234',
            grafanaDhcp4DashboardId: 'dhcp4',
            grafanaDhcp6DashboardId: 'dhcp6',
            keaHostsPullerInterval: 30,
            keaStatsPullerInterval: 31,
            keaStatusPullerInterval: 32,
            keaLeasesPullerInterval: 33,
            enableMachineRegistration: true,
            enableOnlineSoftwareVersions: true,
            enableZoneTransferPruning: true,
            zoneTransferPruningMaxAge: 70,
        }
        spyOn(settingsApi, 'getSettings').and.returnValue(of(settings))
        component.ngOnInit()
        fixture.detectChanges()
        tick()

        expect(settingsApi.getSettings).toHaveBeenCalled()
        expect(component.settingsForm.get('statePullerInterval')?.value).toBe(28)
        expect(component.settingsForm.get('bind9StatsPullerInterval')?.value).toBe(29)
        expect(component.settingsForm.get('grafanaUrl')?.value).toBe('http://localhost:1234')
        expect(component.settingsForm.get('grafanaDhcp4DashboardId')?.value).toBe('dhcp4')
        expect(component.settingsForm.get('grafanaDhcp6DashboardId')?.value).toBe('dhcp6')

        expect(component.settingsForm.get('keaHostsPullerInterval')?.value).toBe(30)
        expect(component.settingsForm.get('keaStatsPullerInterval')?.value).toBe(31)
        expect(component.settingsForm.get('keaStatusPullerInterval')?.value).toBe(32)
        expect(component.settingsForm.get('keaLeasesPullerInterval')?.value).toBe(33)
        expect(component.settingsForm.get('enableMachineRegistration')?.value).toBeTrue()
        expect(component.settingsForm.get('enableOnlineSoftwareVersions')?.value).toBeTrue()

        expect(component.settingsForm.get('enableZoneTransferPruning')?.value).toBeTrue()
        expect(component.settingsForm.get('zoneTransferPruningMaxAge')?.value).toBe(70)
    }))

    it('should display the warning only when the machine registration is enabled', () => {
        const settings: any = {
            enableMachineRegistration: true,
        }
        spyOn(settingsApi, 'getSettings').and.returnValue(of(settings))
        component.ngOnInit()
        fixture.detectChanges()

        let warning = fixture.debugElement.query(By.css('#machine-registration-warning'))
        expect(warning).not.toBeNull()
        expect(warning.nativeElement.textContent).toContain('Machine registration is enabled.')

        component.settingsForm.get('enableMachineRegistration')?.setValue(false)
        fixture.detectChanges()

        warning = fixture.debugElement.query(By.css('#machine-registration-warning'))
        expect(warning).toBeNull()
    })

    it('should display error message upon getting the settings', fakeAsync(() => {
        spyOn(settingsApi, 'getSettings').and.returnValue(throwError({ status: 404 }))
        spyOn(messageService, 'add').and.callThrough()
        component.ngOnInit()
        fixture.detectChanges()
        tick()

        // Error message should have been displayed and the retry button should be displayed.
        expect(messageService.add).toHaveBeenCalledTimes(1)
        const retryBtn = fixture.debugElement.query(By.css('[label=Retry]'))
        expect(retryBtn).not.toBeNull()

        // Simulate retrying.
        component.retry()
        tick()
        fixture.detectChanges()

        expect(messageService.add).toHaveBeenCalledTimes(2)
        expect(fixture.debugElement.nativeElement.innerText).toContain(
            'Fetching current settings from the server failed.'
        )
    }))

    it('should submit the form', fakeAsync(() => {
        const settings: any = {
            statePullerInterval: 28,
            bind9StatsPullerInterval: 29,
            grafanaUrl: 'http://localhost:1234',
            grafanaDhcp4DashboardId: 'dhcp4',
            grafanaDhcp6DashboardId: 'dhcp6',
            keaHostsPullerInterval: 30,
            keaStatsPullerInterval: 31,
            keaStatusPullerInterval: 32,
            keaLeasesPullerInterval: 33,
            enableMachineRegistration: true,
            enableOnlineSoftwareVersions: true,
            enableZoneTransferPruning: true,
            zoneTransferPruningMaxAge: 10,
        }
        const updatedSettings: any = {
            statePullerInterval: 13,
            bind9StatsPullerInterval: 13,
            grafanaUrl: 'http://localhost:4234',
            grafanaDhcp4DashboardId: 'dhcp4',
            grafanaDhcp6DashboardId: 'dhcp6',
            keaHostsPullerInterval: 13,
            keaStatsPullerInterval: 13,
            keaStatusPullerInterval: 13,
            keaLeasesPullerInterval: 13,
            enableMachineRegistration: false,
            enableOnlineSoftwareVersions: false,
            enableZoneTransferPruning: false,
            zoneTransferPruningMaxAge: 61,
        }
        spyOn(settingsApi, 'getSettings').and.returnValue(of(settings))
        spyOn(settingsApi, 'updateSettings').and.callThrough()
        component.ngOnInit()
        fixture.detectChanges()
        tick()

        component.settingsForm.setValue(updatedSettings)
        fixture.detectChanges()

        component.saveSettings()
        expect(settingsApi.updateSettings).toHaveBeenCalledWith(updatedSettings)
    }))

    it('should update the cached settings after saving the settings', () => {
        const settingService = TestBed.inject(SettingService)
        spyOn(settingsApi, 'getSettings').and.returnValue(of({ enableMachineRegistration: true } as any))
        spyOn(settingsApi, 'updateSettings').and.returnValue(of({} as any))
        spyOn(settingService, 'updateSettings')
        component.ngOnInit()
        fixture.detectChanges()

        component.settingsForm.get('enableMachineRegistration')?.setValue(false)
        component.saveSettings()

        expect(settingService.updateSettings).toHaveBeenCalledOnceWith(component.settingsForm.getRawValue())
        expect(settingService.updateSettings).toHaveBeenCalledWith(
            jasmine.objectContaining({ enableMachineRegistration: false })
        )
    })

    it('should not update the cached settings when saving the settings fails', () => {
        const settingService = TestBed.inject(SettingService)
        spyOn(settingsApi, 'getSettings').and.returnValue(of({} as any))
        spyOn(settingsApi, 'updateSettings').and.returnValue(throwError(() => ({ status: 500 })))
        spyOn(settingService, 'updateSettings')
        spyOn(messageService, 'add')
        component.ngOnInit()
        fixture.detectChanges()

        component.saveSettings()

        expect(settingService.updateSettings).not.toHaveBeenCalled()
        expect(messageService.add).toHaveBeenCalledWith(jasmine.objectContaining({ severity: 'error' }))
    })

    it('should validate the form', fakeAsync(() => {
        const settings: any = {
            statePullerInterval: null,
            bind9StatsPullerInterval: null,
            keaHostsPullerInterval: null,
            keaStatsPullerInterval: null,
            keaStatusPullerInterval: null,
            keaLeasesPullerInterval: null,
            zoneTransferPruningMaxAge: 59,
        }
        spyOn(settingsApi, 'getSettings').and.returnValue(of(settings))
        spyOn(settingsApi, 'updateSettings').and.callThrough()
        component.ngOnInit()
        fixture.detectChanges()
        tick()

        // Iteratively correct the values.
        for (const key of Object.keys(settings)) {
            expect(component.settingsForm.invalid).toBeTrue()
            // Minimum value for zone transfer pruning max age is 60 seconds.
            component.settingsForm.get(key)?.setValue(60)
        }
        // The form should eventually be valid.
        expect(component.settingsForm.invalid).toBeFalse()
        flush()
    }))
})
