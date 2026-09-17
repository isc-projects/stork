import { ComponentFixture, TestBed, waitForAsync } from '@angular/core/testing'

import { SubnetBarComponent } from './subnet-bar.component'
import { By } from '@angular/platform-browser'
import { provideRouter } from '@angular/router'
import { Subnet } from '../backend'

describe('SubnetBarComponent', () => {
    let component: SubnetBarComponent
    let fixture: ComponentFixture<SubnetBarComponent>

    beforeEach(waitForAsync(() => {
        TestBed.configureTestingModule({
            providers: [provideRouter([])],
        }).compileComponents()
    }))

    beforeEach(() => {
        fixture = TestBed.createComponent(SubnetBarComponent)
        component = fixture.componentInstance
        fixture.componentRef.setInput('subnet', {
            subnet: '',
            stats: null,
        } as Subnet)
        fixture.detectChanges()
    })

    it('should create', () => {
        expect(component).toBeTruthy()
    })

    it('subnet bar cannot extend beyond the container', async () => {
        /**
         * Returns an IPv6 subnet mock with given utilization. The utilization
         * should be a ratio (from 0% to 100%) of assigned to total NAs/PDs.
         */
        function getSubnet(utilization: number): Subnet {
            return {
                addrUtilization: utilization,
                subnet: '3000::0/24',
                stats: {
                    'total-nas': 100.0,
                    'assigned-nas': (100.0 * utilization) / 100.0,
                    'declined-nas': 0,
                    'total-pds': 200.0,
                    'assigned-pds': (200.0 * utilization) / 100.0,
                },
            } as Subnet
        }

        /** Check if the bar extends beyond the container. */
        function extendBeyond(): boolean {
            const parent = fixture.debugElement.query(By.css('.utilization'))
            const parentElement = parent.nativeElement as Element
            const parentRect = parentElement.getBoundingClientRect()
            const bar = fixture.debugElement.query(By.css('.utilization__bar'))
            const barElement = bar.nativeElement as Element
            const barRect = barElement.getBoundingClientRect()

            if (
                barRect.top < parentRect.top ||
                barRect.bottom > parentRect.bottom ||
                barRect.left < parentRect.left ||
                barRect.right > parentRect.right
            ) {
                return true
            }

            return false
        }

        // Utilization below 100%, usual situation.
        fixture.componentRef.setInput('subnet', getSubnet(50))
        fixture.detectChanges()
        expect(extendBeyond()).toBeFalse()

        // Utilization equals to 100%, the subnet bar should
        // have a maximal width as allowed by the container.
        fixture.componentRef.setInput('subnet', getSubnet(100))
        fixture.detectChanges()
        expect(extendBeyond()).toBeFalse()

        // Utilization above 100%, unusual case, but it shouldn't
        // cause UI glitches.
        fixture.componentRef.setInput('subnet', getSubnet(150))
        fixture.detectChanges()
        expect(extendBeyond()).toBeFalse()

        // Utilization below 0%, invalid or buggy utilization.
        // Anyway, UI shouldn't be broken.
        fixture.componentRef.setInput('subnet', getSubnet(-50))
        fixture.detectChanges()
        expect(extendBeyond()).toBeFalse()
    })

    it('returns the address utilization as a number', () => {
        fixture.componentRef.setInput('subnet', { subnet: '', stats: null, addrUtilization: 42 } as Subnet)
        expect(component.addrUtilization()).toBe(42)
        fixture.componentRef.setInput('subnet', { subnet: '', stats: null, addrUtilization: null } as Subnet)
        expect(component.addrUtilization()).toBe(0)
    })

    it('returns the delegated prefix utilization as a number', () => {
        fixture.componentRef.setInput('subnet', { subnet: '', stats: null, pdUtilization: 42 } as Subnet)
        expect(component.pdUtilization()).toBe(42)
        fixture.componentRef.setInput('subnet', { subnet: '', stats: null, pdUtilization: null } as Subnet)
        expect(component.pdUtilization()).toBe(0)
    })

    it('should detect IPv6 subnets', () => {
        fixture.componentRef.setInput('subnet', { subnet: 'fe80::/64', stats: null } as Subnet)
        expect(component.isIPv6()).toBeTrue()
        fixture.componentRef.setInput('subnet', { subnet: '10.0.0.0/8', stats: null } as Subnet)
        expect(component.isIPv6()).toBeFalse()
    })

    it('should display single bar for IPv4', () => {
        fixture.componentRef.setInput('subnet', { subnet: '10.0.0.0/8', stats: null } as Subnet)
        fixture.detectChanges()
        const elements = fixture.debugElement.queryAll(By.css('.utilization__bar'))
        expect(elements.length).toBe(1)
    })

    it('should display double bar for IPv6', () => {
        fixture.componentRef.setInput('subnet', { subnet: 'fe80::/64', stats: null } as Subnet)
        fixture.detectChanges()
        const elements = fixture.debugElement.queryAll(By.css('.utilization__bar'))
        expect(elements.length).toBe(2)
    })
})
