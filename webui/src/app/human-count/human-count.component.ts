import { Component, computed, input } from '@angular/core'

import { Tooltip } from '@openng/optimus-ui/tooltip'
import { HumanCountPipe } from '../pipes/human-count.pipe'
import { LocalNumberPipe } from '../pipes/local-number.pipe'

// Expected and supported value types for the below component.
type ValueType = number | string | bigint | null

/**
 * Converts a string value to a BigInt if possible, leaving other value
 * types untouched. Used as the `value` input's transform.
 *
 * Unlike OutOfPoolBarComponent's stats setter, this conversion is a pure
 * function of the raw bound value alone -- it doesn't depend on any other
 * input -- so it fits an input() transform rather than needing a
 * separate computed().
 */
function toBigIntIfPossible(value: ValueType): ValueType {
    if (typeof value === 'string') {
        try {
            return BigInt(value)
        } catch {
            // Invalid conversion. Keep it as is.
        }
    }
    return value
}

/**
 * Display a given value in human-readable form using metric prefixes. It
 * generates a tooltip with an exact value visible on hover.
 */
@Component({
    selector: 'app-human-count',
    templateUrl: './human-count.component.html',
    styleUrls: ['./human-count.component.sass'],
    imports: [Tooltip, HumanCountPipe, LocalNumberPipe],
})
export class HumanCountComponent {
    /**
     * The value to display. Strings are converted to numbers (if possible).
     */
    value = input<ValueType, ValueType>(null, { transform: toBigIntIfPossible })

    /**
     * Indicates if the value is set.
     */
    hasValue = computed(() => this.value() != null)

    /**
     * Indicates if the value is set but it isn't a valid number.
     */
    hasInvalidValue = computed(() => {
        if (!this.hasValue()) {
            return false
        }

        const type = typeof this.value()
        if (type === 'number') {
            return isNaN(this.value() as number)
        }
        return type !== 'bigint'
    })

    /**
     * Indicates if the value is a valid number.
     */
    hasValidValue = computed(() => this.hasValue() && !this.hasInvalidValue())
}
