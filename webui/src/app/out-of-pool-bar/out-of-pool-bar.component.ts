import { Component, computed, input } from '@angular/core'

import { UtilizationBarComponent } from '../utilization-bar/utilization-bar.component'

/**
 * A component displaying out of pool utilization bar. It selects and
 * normalizes statistic names related to out of pool usage.
 */
@Component({
    selector: 'app-out-of-pool-bar',
    templateUrl: './out-of-pool-bar.component.html',
    styleUrl: './out-of-pool-bar.component.sass',
    imports: [UtilizationBarComponent],
})
export class OutOfPoolBarComponent {
    /**
     * Subnet or shared network statistics. They are used to display the out
     * of pool utilization.
     * If the statistics are not set or empty after filtering, the bar will not
     * be displayed.
     */
    stats = input<{ [key: string]: number | bigint | string } | null>(null)

    /**
     * Statistics collection time. Optional.
     * This is used for displaying a tooltip with more details.
     */
    statsCollectedAt = input<string | null>(null)

    /**
     * Utilization value for the out of pool bar.
     * Value in percentages in range from 0 to 100.
     * If the value is null or undefined, the bar will not be displayed.
     */
    utilization = input<number | null>(null)

    /**
     * Indicates whether the delegated prefix statistics should be extracted
     * from all provided statistics.
     * If true, the statistics will be filtered to include only those related
     * to delegated prefixes.
     * If false, the statistics will be filtered to include only those related
     * to addresses.
     */
    isPD = input<boolean>(false)

    /**
     * Returns the out of pool statistics. The names of the statistics
     * are without the "out-of-pool" infix.
     *
     * Derived from both the `stats` and `isPD` inputs, so it recomputes
     * whenever either one changes -- unlike the previous `set stats()`
     * version, which only re-filtered when `stats` itself was reassigned
     * and could go stale if `isPD` changed afterwards.
     */
    filteredStats = computed<{ [key: string]: number | bigint | string } | null>(() => {
        const stats = this.stats()
        if (stats == null) {
            return null
        }

        const isPD = this.isPD()

        // Filter out the entries that are related to out-of-pool usage.
        return Object.fromEntries(
            Object.entries(stats)
                .filter(([key]) => key.includes('out-of-pool'))
                .filter(([key]) => (isPD ? key.endsWith('pds') : key.endsWith('addresses') || key.endsWith('nas')))
                .map(([key, val]) => [key.replace('out-of-pool-', ''), val])
        )
    })

    /**
     * Indicates whether the out of pool bar should be displayed.
     */
    hasOutOfPoolData = computed(() => {
        const filteredStats = this.filteredStats()
        return (
            // The statistics must be set.
            filteredStats != null &&
            // Any total statistics must be non-zero.
            // Warning: the counters must be compared with non-strict equality
            // because they may be BigInt or number or string.
            (('total-nas' in filteredStats && filteredStats['total-nas'] != 0) ||
                ('total-addresses' in filteredStats && filteredStats['total-addresses'] != 0) ||
                ('total-pds' in filteredStats && filteredStats['total-pds'] != 0))
        )
    })
}
