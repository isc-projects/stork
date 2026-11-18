import { ComponentRef } from '@angular/core'
import { ComponentFixture, TestBed, tick, fakeAsync } from '@angular/core/testing'
import { HttpErrorResponse } from '@angular/common/http'

import { HeatMapComponent } from './heat-map.component'
import { MessageService } from '@openng/optimus-ui/api'
import { DHCPService } from '../backend'
import { throwError } from 'rxjs'

describe('HeatMapComponent', () => {
    let component: HeatMapComponent
    let componentRef: ComponentRef<HeatMapComponent>
    let msgService: MessageService
    let dhcpApi: DHCPService
    let fixture: ComponentFixture<HeatMapComponent>

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            imports: [HeatMapComponent],
            providers: [MessageService],
        }).compileComponents()

        fixture = TestBed.createComponent(HeatMapComponent)
        component = fixture.componentInstance
        componentRef = fixture.componentRef
        dhcpApi = fixture.debugElement.injector.get(DHCPService)
        msgService = fixture.debugElement.injector.get(MessageService)
        await fixture.whenStable()
    })

    it('should create', () => {
        expect(component).toBeTruthy()
    })

    it('should show a notification message when a network request fails', fakeAsync(() => {
        spyOn(dhcpApi, 'getSubnetAllocationHistogram').and.returnValue(
            throwError(() => {
                return new HttpErrorResponse({
                    status: 500,
                    statusText: 'internal server error',
                    url: 'http://localhost/api/subnets/1/allocation-histogram',
                })
            })
        )
        spyOn(msgService, 'add')

        fixture.componentRef.setInput('subnetID', 1)
        tick()
        fixture.detectChanges()

        expect(dhcpApi.getSubnetAllocationHistogram).toHaveBeenCalled()
        expect(msgService.add).toHaveBeenCalled()
    }))
})
