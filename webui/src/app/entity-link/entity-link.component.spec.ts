import { ComponentFixture, TestBed, waitForAsync } from '@angular/core/testing'
import { EntityLinkComponent } from './entity-link.component'
import { By } from '@angular/platform-browser'
import { provideRouter } from '@angular/router'
import { Daemon, LeasesSearchErredDaemon, LocalHost, LocalSharedNetwork, LocalSubnet, LocalZone } from '../backend'

describe('EntityLinkComponent', () => {
    let component: EntityLinkComponent
    let fixture: ComponentFixture<EntityLinkComponent>

    beforeEach(waitForAsync(() => {
        TestBed.configureTestingModule({
            providers: [provideRouter([])],
        }).compileComponents()
    }))

    beforeEach(() => {
        fixture = TestBed.createComponent(EntityLinkComponent)
        component = fixture.componentInstance
        fixture.detectChanges()
    })

    it('should create', () => {
        expect(component).toBeTruthy()
    })

    it('should construct daemon link', () => {
        fixture.componentRef.setInput('entity', 'daemon')
        fixture.componentRef.setInput('attrs', { id: 98, name: 'dhcp4' })
        fixture.componentRef.setInput('showEntityName', false)
        fixture.detectChanges()
        const link = fixture.debugElement.query(By.css('#daemon-link-98'))
        expect(link.attributes.href).toEqual('/daemons/98')
        expect(link.nativeElement.innerText).toEqual('[98]\u00a0DHCPv4')
        expect(link.attributes.href).toEqual('/daemons/98')

        // Test entity name is not displayed.
        let native = fixture.nativeElement
        expect(native.textContent).not.toContain('daemon')

        // Display entity name.
        fixture.componentRef.setInput('showEntityName', true)
        fixture.detectChanges()
        native = fixture.nativeElement
        expect(native.textContent).toContain('daemon')
        fixture.componentRef.setInput('showEntityName', false)

        // Test that entity link from LocalSubnet.
        const subnet: LocalSubnet = {
            id: 24,
            daemonId: 42,
            daemonLabel: 'DHCPv4@localhost',
        }
        fixture.componentRef.setInput('attrs', subnet)
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('[42]\u00a0DHCPv4@localhost')
        expect(link.attributes.href).toEqual('/daemons/42')

        // Test entity link from LocalSharedNetwork.
        const sharedNetwork: LocalSharedNetwork = {
            daemonId: 42,
            daemonLabel: 'DHCPv4@localhost',
        }
        fixture.componentRef.setInput('attrs', sharedNetwork)
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('[42]\u00a0DHCPv4@localhost')
        expect(link.attributes.href).toEqual('/daemons/42')

        // Test entity link from LocalHost.
        const host: LocalHost = {
            bootFileName: 'pxelinux.0',
            clientClasses: ['class1', 'class2'],
            dataSource: 'api',
            hostname: 'host',
            serverHostname: 'server',
            daemonId: 42,
            daemonLabel: 'DHCPv4@localhost',
        }
        fixture.componentRef.setInput('attrs', host)
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('[42]\u00a0DHCPv4@localhost')
        expect(link.attributes.href).toEqual('/daemons/42')

        // Test entity link from LocalZone.
        const zone: LocalZone = {
            daemonId: 42,
            daemonLabel: 'DHCPv4@localhost',
            loadedAt: '2024-06-01T12:00:00Z',
            rpz: true,
            serial: 12345,
            view: 'default',
            zoneClass: 'IN',
            zoneType: 'primary',
        }
        fixture.componentRef.setInput('attrs', zone)
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('[42]\u00a0DHCPv4@localhost')
        expect(link.attributes.href).toEqual('/daemons/42')

        // Test entity link from Daemon.
        const daemon: Daemon = {
            id: 42,
            name: 'dhcp4',
            label: 'DHCPv4@localhost',
            active: true,
            machineId: 1,
            machineLabel: 'localhost',
            monitored: true,
            pid: 1234,
            version: '1.0.0',
        }
        fixture.componentRef.setInput('attrs', daemon)
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('[42]\u00a0DHCPv4')
        expect(link.attributes.href).toEqual('/daemons/42')

        // Test entity link from LeasesSearchErredDaemon.
        const erredDaemon: LeasesSearchErredDaemon = {
            id: 42,
            label: 'DHCPv4@localhost',
        }
        fixture.componentRef.setInput('attrs', erredDaemon)
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('[42]\u00a0DHCPv4@localhost')
        expect(link.attributes.href).toEqual('/daemons/42')

        // Test entity link for missing daemon ID.
        fixture.componentRef.setInput('attrs', { name: 'dhcp4' })
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('DHCPv4')
        expect(link.attributes.href).toEqual('/daemons')

        // Test entity link for numeric zero daemon ID.
        fixture.componentRef.setInput('attrs', { id: 0, name: 'dhcp4' })
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('DHCPv4')
        expect(link.attributes.href).toEqual('/daemons')

        // Test entity link for string zero daemon ID.
        fixture.componentRef.setInput('attrs', { id: '0', name: 'dhcp4' })
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('DHCPv4')
        expect(link.attributes.href).toEqual('/daemons')
    })

    it('should construct machine link', () => {
        fixture.componentRef.setInput('entity', 'machine')
        fixture.componentRef.setInput('attrs', { id: 5, address: '192.0.2.10' })
        fixture.componentRef.setInput('showEntityName', false)
        fixture.detectChanges()
        const link = fixture.debugElement.query(By.css('#machine-link'))
        expect(link.attributes.href).toEqual('/machines/5')
        expect(link.nativeElement.innerText).toEqual('[5]\u00a0192.0.2.10')

        // Test entity name is not displayed.
        let native = fixture.nativeElement
        expect(native.textContent).not.toContain('machine')

        // Display entity name.
        fixture.componentRef.setInput('showEntityName', true)
        fixture.detectChanges()
        native = fixture.nativeElement
        expect(native.textContent).toContain('machine')
    })

    it('should construct user link with login', () => {
        fixture.componentRef.setInput('entity', 'user')
        fixture.componentRef.setInput('attrs', { id: 7, login: 'turtle' })
        fixture.componentRef.setInput('showEntityName', false)
        fixture.detectChanges()
        const link = fixture.debugElement.query(By.css('#user-link'))
        expect(link.attributes.href).toEqual('/users/7')
        expect(link.nativeElement.innerText).toEqual('[7]\u00a0turtle')

        // Test entity name is not displayed.
        let native = fixture.nativeElement
        expect(native.textContent).not.toContain('user')

        // Display entity name.
        fixture.componentRef.setInput('showEntityName', true)
        fixture.detectChanges()
        native = fixture.nativeElement
        expect(native.textContent).toContain('user')
    })

    it('should construct user link with email', () => {
        fixture.componentRef.setInput('entity', 'user')
        fixture.componentRef.setInput('attrs', { id: 7, email: 'mouse@example.org' })
        fixture.componentRef.setInput('showEntityName', false)
        fixture.detectChanges()
        const link = fixture.debugElement.query(By.css('#user-link'))
        expect(link.attributes.href).toEqual('/users/7')
        expect(link.nativeElement.innerText).toEqual('[7]\u00a0mouse@example.org')

        // Test entity name is not displayed.
        let native = fixture.nativeElement
        expect(native.textContent).not.toContain('user')

        // Display entity name.
        fixture.componentRef.setInput('showEntityName', true)
        fixture.detectChanges()
        native = fixture.nativeElement
        expect(native.textContent).toContain('user')
    })

    it('should construct host link', () => {
        fixture.componentRef.setInput('entity', 'host')
        fixture.componentRef.setInput('attrs', { id: 8, label: 'mouse.example.org' })
        fixture.componentRef.setInput('showEntityName', false)
        fixture.detectChanges()
        const link = fixture.debugElement.query(By.css('#host-link'))
        expect(link.attributes.href).toEqual('/dhcp/hosts/8')
        expect(link.nativeElement.innerText).toEqual('mouse.example.org')

        // Test entity name is not displayed.
        let native = fixture.nativeElement
        expect(native.textContent).not.toContain('host')

        // Display entity name.
        fixture.componentRef.setInput('showEntityName', true)
        fixture.detectChanges()
        native = fixture.nativeElement
        expect(native.textContent).toContain('host')

        // Show the identifier.
        fixture.componentRef.setInput('showIdentifier', true)
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('[8]\u00a0mouse.example.org')
    })

    it('should construct subnet link', () => {
        fixture.componentRef.setInput('entity', 'subnet')
        fixture.componentRef.setInput('attrs', { id: 8, subnet: 'fe80::/64' })
        fixture.componentRef.setInput('showEntityName', false)
        fixture.detectChanges()
        const link = fixture.debugElement.query(By.css('#subnet-link'))
        expect(link.attributes.href).toEqual('/dhcp/subnets/8')
        expect(link.nativeElement.innerText).toEqual('fe80::/64')

        // Test entity name is not displayed.
        let native = fixture.nativeElement
        expect(native.textContent).not.toContain('subnet')

        // Display entity name.
        fixture.componentRef.setInput('showEntityName', true)
        fixture.detectChanges()
        native = fixture.nativeElement
        expect(native.textContent).toContain('subnet')

        // Show the identifier.
        fixture.componentRef.setInput('showIdentifier', true)
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('[8] fe80::/64')
    })

    it('should construct a shared network link', () => {
        fixture.componentRef.setInput('entity', 'shared-network')
        fixture.componentRef.setInput('attrs', { id: 9, name: 'frog' })
        fixture.componentRef.setInput('showEntityName', false)
        fixture.detectChanges()
        const link = fixture.debugElement.query(By.css('#shared-network-link'))
        expect(link.attributes.href).toEqual('/dhcp/shared-networks/9')
        expect(link.nativeElement.innerText).toEqual('frog')

        // Test entity name is not displayed.
        let native = fixture.nativeElement
        expect(native.textContent).not.toContain('subnet')

        // Display entity name.
        fixture.componentRef.setInput('showEntityName', true)
        fixture.detectChanges()
        native = fixture.nativeElement
        expect(native.textContent).toContain('shared network')

        // Show the identifier.
        fixture.componentRef.setInput('showIdentifier', true)
        fixture.detectChanges()
        expect(link.nativeElement.innerText).toEqual('[9]\u00a0frog')
    })
})
