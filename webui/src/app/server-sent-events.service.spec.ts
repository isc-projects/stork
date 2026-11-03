import { provideHttpClient, withInterceptorsFromDi } from '@angular/common/http'
import { provideHttpClientTesting } from '@angular/common/http/testing'
import { TestBed } from '@angular/core/testing'
import { provideRouter } from '@angular/router'
import { MessageService } from 'primeng/api'

import { AuthService } from './auth.service'
import { ServerSentEventsService } from './server-sent-events.service'

describe('ServerSentEventsService', () => {
    let service: ServerSentEventsService
    let authService: AuthService

    beforeEach(() => {
        TestBed.configureTestingModule({
            providers: [
                MessageService,
                provideRouter([]),
                provideHttpClient(withInterceptorsFromDi()),
                provideHttpClientTesting(),
            ],
        })
        service = TestBed.inject(ServerSentEventsService)
        authService = TestBed.inject(AuthService)
    })

    it('should be created', () => {
        expect(service).toBeTruthy()
    })

    it('should receive the connectivity events', () => {
        spyOn(service, 'addEventListeners')

        let observable = service.receivePriorityEvents()
        expect(observable).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledWith('/sse?stream=connectivity&stream=registration')
    })

    it('should receive the connectivity and message events', () => {
        spyOn(service, 'addEventListeners')

        let filter = {}
        let observable = service.receivePriorityAndMessageEvents(filter)
        expect(observable).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledWith(
            '/sse?stream=connectivity&stream=registration&stream=message'
        )
    })

    it('should receive the message events with filters', () => {
        spyOn(service, 'addEventListeners')

        let filter = {
            level: 1,
            machineId: 2,
            daemonName: 'dhcp4',
            userId: 3,
        }
        let observable = service.receivePriorityAndMessageEvents(filter)
        expect(observable).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledWith(
            '/sse?machineId=2&daemonName=dhcp4&userId=3&level=1&stream=connectivity&stream=registration&stream=message'
        )
    })

    it('should not reconnect when the connectivity events are subscribed to', () => {
        spyOn(service, 'addEventListeners')

        let filter = {}
        let observable = service.receivePriorityAndMessageEvents(filter)
        expect(observable).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledWith(
            '/sse?stream=connectivity&stream=registration&stream=message'
        )

        observable = service.receivePriorityEvents()
        expect(observable).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledOnceWith(
            '/sse?stream=connectivity&stream=registration&stream=message'
        )
    })

    it('should reconnect when the message events are not subscribed to', () => {
        spyOn(service, 'addEventListeners')
        spyOn(service, 'closeEventSource')

        let observable = service.receivePriorityEvents()
        expect(observable).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledWith('/sse?stream=connectivity&stream=registration')
        expect(service.closeEventSource).toHaveBeenCalledTimes(1)

        let filter = {}
        observable = service.receivePriorityAndMessageEvents(filter)
        expect(observable).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledTimes(2)
        expect(service.addEventListeners).toHaveBeenCalledWith(
            '/sse?stream=connectivity&stream=registration&stream=message'
        )
        expect(service.closeEventSource).toHaveBeenCalledTimes(2)
    })

    it('should reconnect when the filtering rules change', () => {
        spyOn(service, 'addEventListeners')

        expect(
            service.receivePriorityAndMessageEvents({
                machineId: 1,
            })
        ).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledTimes(1)
        expect(service.addEventListeners).toHaveBeenCalledWith(
            '/sse?machineId=1&stream=connectivity&stream=registration&stream=message'
        )

        expect(
            service.receivePriorityAndMessageEvents({
                daemonId: 1,
            })
        ).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledTimes(2)
        expect(service.addEventListeners).toHaveBeenCalledWith(
            '/sse?daemonId=1&stream=connectivity&stream=registration&stream=message'
        )

        expect(
            service.receivePriorityAndMessageEvents({
                machineId: 2,
            })
        ).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledTimes(3)
        expect(service.addEventListeners).toHaveBeenCalledWith(
            '/sse?machineId=2&stream=connectivity&stream=registration&stream=message'
        )

        expect(
            service.receivePriorityAndMessageEvents({
                machineId: 2,
                daemonName: 'dhcp4',
            })
        ).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledTimes(4)
        expect(service.addEventListeners).toHaveBeenCalledWith(
            '/sse?machineId=2&daemonName=dhcp4&stream=connectivity&stream=registration&stream=message'
        )

        expect(
            service.receivePriorityAndMessageEvents({
                machineId: 2,
                daemonName: 'named',
            })
        ).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledTimes(5)
        expect(service.addEventListeners).toHaveBeenCalledWith(
            '/sse?machineId=2&daemonName=named&stream=connectivity&stream=registration&stream=message'
        )

        expect(
            service.receivePriorityAndMessageEvents({
                machineId: 2,
                daemonName: 'named',
                userId: 1,
            })
        ).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledTimes(6)
        expect(service.addEventListeners).toHaveBeenCalledWith(
            '/sse?machineId=2&daemonName=named&userId=1&stream=connectivity&stream=registration&stream=message'
        )

        // If the filtering rules don't change there should be no attempt to reconnect.
        expect(
            service.receivePriorityAndMessageEvents({
                machineId: 2,
                daemonName: 'named',
                userId: 1,
            })
        ).toBeTruthy()
        expect(service.addEventListeners).toHaveBeenCalledTimes(6)
    })

    it('should disconnect when the user is logged out', () => {
        spyOn(service, 'closeEventSource')
        authService.destroyAuthenticatedUser()
        expect(service.closeEventSource).toHaveBeenCalledTimes(1)
    })
})
