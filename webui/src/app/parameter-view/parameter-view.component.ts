import { Component, computed, input } from '@angular/core'
import { KeyValuePipe } from '@angular/common'
import { PlaceholderPipe } from '../pipes/placeholder.pipe'
import { UncamelPipe } from '../pipes/uncamel.pipe'
import { UnhyphenPipe } from '../pipes/unhyphen.pipe'

/**
 * A component displaying a parameter in the cascaded parameters board.
 *
 * If a parameter has a basic type it is displayed as is. If it is an
 * object or an array, its values are displayed as a list.
 */
@Component({
    selector: 'app-parameter-view',
    templateUrl: './parameter-view.component.html',
    styleUrl: './parameter-view.component.sass',
    imports: [KeyValuePipe, PlaceholderPipe, UncamelPipe, UnhyphenPipe],
})
export class ParameterViewComponent {
    /**
     * Input parameter to be displayed.
     */
    parameter = input<string | number | boolean | Array<any> | Object | null>(null)

    /**
     * Checks if the specified parameter is an object.
     */
    isParameterObject = computed(() => !Array.isArray(this.parameter()) && typeof this.parameter() === 'object')

    /**
     * Checks if object parameter has any values.
     *
     * It is used to determine if the placeholder should be displayed
     * instead of the key/value pairs.
     */
    parameterObjectHasValues = computed(
        () => this.parameter() && this.isParameterObject() && Object.keys(this.parameterAsRecord()).length > 0
    )

    /**
     * Casts the parameter to a record.
     */
    parameterAsRecord = computed(() => this.parameter() as Record<string, any>)

    /**
     * Checks if the parameter is an array.
     */
    isParameterArray = computed(() => Array.isArray(this.parameter()))

    /**
     * Casts the parameter to an array.
     */
    parameterAsArray = computed(() => this.parameter() as Array<any>)

    /**
     * Checks if the parameter has a basic type.
     */
    isParameterBasicType = computed(() => !this.isParameterObject() && !this.isParameterArray())

    /**
     * Casts the parameter to a basic scalar type for the template.
     *
     * Used only when {@link isParameterBasicType} is true; the cast mirrors
     * {@link parameterAsRecord} / {@link parameterAsArray} for the other branches.
     */
    parameterAsBasic = computed(() => this.parameter() as string | number | boolean | null)
}
