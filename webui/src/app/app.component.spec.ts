import { ComponentFixture, fakeAsync, TestBed, tick, waitForAsync } from '@angular/core/testing'
import { AppComponent } from './app.component'
import { AppsVersions, Settings, UsersService } from './backend'
import { provideHttpClientTesting } from '@angular/common/http/testing'
import { MessageService } from '@openng/optimus-ui/api'
import { provideNoopAnimations } from '@angular/platform-browser/animations'
import { ServerSentEventsService, ServerSentEventsTestingService } from './server-sent-events.service'
import { SettingService } from './setting.service'
import { of } from 'rxjs'
import { AuthService } from './auth.service'
import { ServerDataService } from './server-data.service'
import { Severity, VersionAlert, VersionService } from './version.service'
import { By } from '@angular/platform-browser'
import { provideHttpClient, withInterceptorsFromDi } from '@angular/common/http'
import { provideRouter } from '@angular/router'

describe('AppComponent', () => {
    let component: AppComponent
    let fixture: ComponentFixture<AppComponent>
    let authService: AuthService
    let userService: UsersService
    let settingService: SettingService
    let serverDataService: ServerDataService
    let versionServiceStub: Partial<VersionService>

    beforeEach(waitForAsync(() => {
        versionServiceStub = {
            getVersionAlert: () => of({ severity: Severity.error, detected: true } as VersionAlert),
            getCurrentData: () => of({} as AppsVersions),
        }

        TestBed.configureTestingModule({
            providers: [
                MessageService,
                { provide: ServerSentEventsService, useClass: ServerSentEventsTestingService },
                { provide: VersionService, useValue: versionServiceStub },
                provideNoopAnimations(),
                provideHttpClient(withInterceptorsFromDi()),
                provideHttpClientTesting(),
                provideRouter([{ path: 'abc', component: AppComponent }]),
            ],
        }).compileComponents()
        authService = TestBed.inject(AuthService)
        userService = TestBed.inject(UsersService)
        settingService = TestBed.inject(SettingService)
        serverDataService = TestBed.inject(ServerDataService)
        TestBed.inject(VersionService)
    }))

    beforeEach(() => {
        spyOn(userService, 'createSession').and.returnValues(
            of({
                id: 1,
                login: 'foo',
                email: 'foo@bar.baz',
                name: 'foo',
                lastname: 'bar',
                groups: [],
            } as any),
            of({
                id: 1,
                login: 'foo',
                email: 'foo@bar.baz',
                name: 'foo',
                lastname: 'bar',
                groups: [1],
            } as any)
        )
        authService.login('boz', 'foo', 'bar', 'abc')
        fixture = TestBed.createComponent(AppComponent)
        component = fixture.componentInstance
    })

    it('should create the app', () => {
        expect(component).toBeTruthy()
    })

    it(`should have necessary menu items`, () => {
        // This is the list of menu elements that are expected to be there.
        const expMenuItems = [
            'DHCP',
            'Dashboard',
            'Host Reservations',
            'Subnets',
            'Shared Networks',
            'Services',
            'Kea Daemons',
            'DNS Daemons',
            'Machines',
            'Grafana',
            'Monitoring',
            'Events',
            'Configuration',
            'Users',
            'Settings',
            'Help',
            'Stork Manual',
            'Stork API Docs (SwaggerUI)',
            'Stork API Docs (Redoc)',
            'BIND 9 Manual',
            'Kea Manual',
        ]

        // List of menu items that are expected to be hidden. Unless listed here, the test expects
        // the menu item to be visible.
        const expHiddenItems = ['DHCP', 'Kea Daemons', 'DNS Daemons', 'Grafana', 'Users']

        for (const name of expMenuItems) {
            // Check if the menu item is there
            const m = component.getMenuItem(name)
            expect(m).toBeTruthy()

            // Check if the menu is hidden or visible. See the expHiddenItems list above.
            if (expHiddenItems.includes(name)) {
                expect(m.visible === true).toBeFalsy()
            } else {
                // If defined, it must be visible. If not defined, the default is it's visible.
                if ('visible' in m) {
                    expect(m.visible === true).toBeTruthy()
                }
            }
        }
    })

    it('should render title', () => {
        const fixture = TestBed.createComponent(AppComponent)
        fixture.detectChanges()
        const compiled = fixture.debugElement.nativeElement
        expect(compiled).toBeTruthy()
        // This works in a browser, but not here.
        // expect(document.querySelector('app-login-screen').textContent).toContain('Dashboard for')
    })

    it('should show grafana menu item', fakeAsync(() => {
        const settings: Settings = {
            grafanaUrl: 'http://localhost:3000',
        }
        spyOn(settingService, 'getSettings').and.returnValue(of(settings))
        spyOn(serverDataService, 'getDaemonsStats').and.returnValue(of({} as any))
        component.ngOnInit()
        tick()
        fixture.detectChanges()

        expect(serverDataService.getDaemonsStats).toHaveBeenCalled()
        expect(settingService.getSettings).toHaveBeenCalled()
        const menuItem = component.getMenuItem('Grafana')
        expect(menuItem).toBeTruthy()
        expect(menuItem.visible).toBeTrue()
    }))

    it('should display the warning badges when the machine registration is enabled', () => {
        component.setSettingsMenuItems({ enableMachineRegistration: true })

        for (const label of ['Settings', 'Configuration']) {
            const menuItem = component.getMenuItem(label)
            expect(menuItem.badge).toBe(' ')
            expect(menuItem.badgeStyleClass).toContain('p-badge-dot')
            expect(menuItem.badgeStyleClass).toContain('p-badge-warn')
        }

        component.setSettingsMenuItems({ enableMachineRegistration: false })

        for (const label of ['Settings', 'Configuration']) {
            expect(component.getMenuItem(label).badge).toBeUndefined()
        }
    })

    it('should show and hide the grafana menu item depending on the settings', () => {
        component.setSettingsMenuItems({ grafanaUrl: 'http://localhost:3000' })
        let menuItem = component.getMenuItem('Grafana')
        expect(menuItem.visible).toBeTrue()
        expect(menuItem.url).toBe('http://localhost:3000')

        component.setSettingsMenuItems({ grafanaUrl: '' })
        menuItem = component.getMenuItem('Grafana')
        expect(menuItem.visible).toBeFalse()
    })

    it('should not modify the menu items when no settings are provided', () => {
        component.setSettingsMenuItems({ enableMachineRegistration: true, grafanaUrl: 'http://localhost:3000' })
        const menuItems = component.menuItems

        component.setSettingsMenuItems(null)

        expect(component.menuItems).toBe(menuItems)
        expect(component.getMenuItem('Settings').badge).toBe(' ')
        expect(component.getMenuItem('Grafana').visible).toBeTrue()
    })

    it('should update the menu items when the cached settings are updated', () => {
        spyOn(serverDataService, 'getDaemonsStats').and.returnValue(of({} as any))
        component.ngOnInit()

        expect(component.getMenuItem('Settings').badge).toBeUndefined()

        settingService.updateSettings({ enableMachineRegistration: true })

        expect(component.getMenuItem('Settings').badge).toBe(' ')
        expect(component.getMenuItem('Configuration').badge).toBe(' ')

        settingService.updateSettings({ enableMachineRegistration: false })

        expect(component.getMenuItem('Settings').badge).toBeUndefined()
        expect(component.getMenuItem('Configuration').badge).toBeUndefined()
    })

    it('should display version alert when detected', () => {
        fixture.detectChanges()
        let badges = fixture.debugElement.queryAll(By.css('.p-badge'))
        expect(badges).toBeTruthy()
        expect(badges.length).toBeGreaterThan(0)
        expect(badges.length).toEqual(2)

        // Check if error severity badge is shown in top bar menu.
        expect(badges[0].classes.hasOwnProperty('p-badge-dot')).toBeTrue()
        expect(badges[0].classes.hasOwnProperty('p-badge-danger')).toBeTrue()

        expect(badges[1].classes.hasOwnProperty('p-badge-dot')).toBeTrue()
        expect(badges[1].classes.hasOwnProperty('p-badge-danger')).toBeTrue()
    })
})
