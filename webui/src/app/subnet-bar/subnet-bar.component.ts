import { Component, computed, input } from '@angular/core'
import { Subnet } from '../backend'
import { UtilizationBarComponent } from '../utilization-bar/utilization-bar.component'
import { EntityLinkComponent } from '../entity-link/entity-link.component'

/**
 * Component that presents subnet as a bar with a sub-bar that shows utilizations in %.
 * It also shows details in a tooltip.
 */
@Component({
    selector: 'app-subnet-bar',
    templateUrl: './subnet-bar.component.html',
    styleUrls: ['./subnet-bar.component.sass'],
    imports: [UtilizationBarComponent, EntityLinkComponent],
})
export class SubnetBarComponent {
    /**
     * The subnet.
     */
    subnet = input.required<Subnet>()

    /**
     * Returns the address utilization. It guaranties that the number will be
     * returned.
     */
    addrUtilization = computed(() => this.subnet().addrUtilization ?? 0)

    /**
     * Returns the delegated prefix utilization. It guaranties that the number
     * will be returned.
     */
    pdUtilization = computed(() => this.subnet().pdUtilization ?? 0)

    /**
     * Returns true if the subnet is IPv6.
     */
    isIPv6 = computed(() => this.subnet().subnet.includes(':'))
}
