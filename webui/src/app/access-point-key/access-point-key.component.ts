import { Component, computed, inject, input, signal } from '@angular/core'
import { ServicesService } from '../backend'

import { Button } from '@openng/optimus-ui/button'

/**
 * Control that allows to fetch the access point key on demand.
 */
@Component({
    selector: 'app-access-point-key',
    templateUrl: './access-point-key.component.html',
    styleUrls: ['./access-point-key.component.sass'],
    imports: [Button],
})
export class AccessPointKeyComponent {
    private servicesApi = inject(ServicesService)

    /**
     * Daemon ID.
     */
    daemonId = input.required<number>()

    /**
     * Access point type.
     */
    accessPointType = input.required<string>()

    /**
     * The authentication key fetched from the API.
     *
     * Unlike the input-derived computed() signals elsewhere in this
     * migration series, this is independent state set from an async
     * callback (the getAccessPointKey() response), not derived from an
     * input -- a plain writable signal() is the right primitive here.
     */
    key = signal<string | null | undefined>(undefined)

    /**
     * Indicates if the authentication key is loading.
     */
    isKeyLoading = computed(() => this.key() === null)

    /**
     * Indicates if the authentication key related to a given access point
     * is already fetched.
     */
    isKeyFetched = computed(() => this.key() != null)

    /**
     * Indicates if the authentication key related to a given access point
     * is already fetched and it is empty.
     */
    isKeyEmpty = computed(() => this.key() === '')

    /**
     * Callback called when the user requests getting the authentication key.
     */
    onAuthenticationKeyRequest() {
        // Set loading state for a given access point.
        this.key.set(null)
        this.servicesApi
            .getAccessPointKey(this.daemonId(), this.accessPointType())
            .toPromise()
            .then((key) => {
                // Set the new key.
                this.key.set(key)
            })
            .catch(() => {
                // Reset the loading state.
                this.key.set(undefined)
            })
    }
}
