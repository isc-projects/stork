import { TestBed } from '@angular/core/testing'

import { SettingService } from './setting.service'
import { provideHttpClientTesting } from '@angular/common/http/testing'
import { Router } from '@angular/router'
import { MessageService } from '@openng/optimus-ui/api'
import { provideHttpClient, withInterceptorsFromDi } from '@angular/common/http'

describe('SettingService', () => {
    beforeEach(() =>
        TestBed.configureTestingModule({
            providers: [
                MessageService,
                {
                    provide: Router,
                    useValue: {},
                },
                provideHttpClient(withInterceptorsFromDi()),
                provideHttpClientTesting(),
            ],
        })
    )

    it('should be created', () => {
        const service: SettingService = TestBed.inject(SettingService)
        expect(service).toBeTruthy()
    })

    it('should emit the updated settings to the subscribers', () => {
        const service: SettingService = TestBed.inject(SettingService)
        const received: any[] = []
        const subscription = service.getSettings().subscribe((settings) => received.push(settings))

        service.updateSettings({ enableMachineRegistration: true, grafanaUrl: 'http://localhost:3000' })

        // The first value is the initial empty object.
        expect(received.length).toBe(2)
        expect(received[0]).toEqual({})
        expect(received[1]).toEqual({ enableMachineRegistration: true, grafanaUrl: 'http://localhost:3000' })
        subscription.unsubscribe()
    })
})
