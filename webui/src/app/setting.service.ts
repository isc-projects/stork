import { Injectable, inject } from '@angular/core'
import { BehaviorSubject } from 'rxjs'

import { AuthService } from './auth.service'
import { SettingsService } from './backend/api/api'
import { Settings } from './backend'

@Injectable({
    providedIn: 'root',
})
export class SettingService {
    private auth = inject(AuthService)
    private settingsApi = inject(SettingsService)

    private settingsBS = new BehaviorSubject({})

    constructor() {
        // Only get the settings when the user is logged in.
        this.auth.currentUser$.subscribe(() => {
            if (this.auth.currentUserValue) {
                this.settingsApi.getSettings().subscribe(
                    (data) => {
                        this.settingsBS.next(data)
                    },
                    (err) => {
                        console.info('Problem getting settings', err)
                    }
                )
            }
        })
    }

    /** Returns the server settings as observable. */
    getSettings() {
        return this.settingsBS.asObservable()
    }

    /**
     * Replaces the cached server settings and notifies all subscribers.
     *
     * It should be called after the settings have been successfully saved
     * in the server (e.g., on the Settings page), so the components using
     * the settings don't have to wait for the next login to get the new
     * values.
     *
     * @param settings new server settings.
     */
    updateSettings(settings: Settings) {
        this.settingsBS.next(settings)
    }
}
