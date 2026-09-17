import { Component, computed, input } from '@angular/core'
import {
    AbstractControl,
    FormArray,
    FormGroup,
    UntypedFormGroup,
    FormsModule,
    ReactiveFormsModule,
    FormRecord,
} from '@angular/forms'
import { getSeverityByIndex, uncamelCase } from '../utils'
import { SelectableClientClass } from '../forms/selectable-client-class'
import { NgTemplateOutlet } from '@angular/common'
import { Checkbox } from '@openng/optimus-ui/checkbox'
import { Tag } from '@openng/optimus-ui/tag'
import { MultiSelect } from '@openng/optimus-ui/multiselect'
import { Select } from '@openng/optimus-ui/select'
import { ArrayValueSetFormComponent } from '../array-value-set-form/array-value-set-form.component'
import { InputText } from '@openng/optimus-ui/inputtext'
import { TriStateCheckboxComponent } from '../tri-state-checkbox/tri-state-checkbox.component'
import { InputNumber } from '@openng/optimus-ui/inputnumber'
import { DhcpClientClassSetFormComponent } from '../dhcp-client-class-set-form/dhcp-client-class-set-form.component'
import { Button } from '@openng/optimus-ui/button'

/**
 * A component providing a form for editing configuration parameters.
 *
 * This component is useful when it is desired to edit configuration
 * parameters for all servers or for each server individually. A Kea
 * subnet configuration is a good example. The subnet configuration can
 * be shared by multiple Kea servers. Typically, the servers use consistent
 * subnet configurations, but some selected values may differ. This
 * form allows for editing and applying the same values for all servers
 * with optionally unlocking individual values for different servers.
 *
 * The form supports primitive types of parameters (i.e., string, number
 * and boolean), and one array type (i.e., string[]) which should only
 * be used for specifying DHCP client classes. Complex parameter types
 * are not supported by this component.
 */
@Component({
    selector: 'app-shared-parameters-form',
    templateUrl: './shared-parameters-form.component.html',
    styleUrls: ['./shared-parameters-form.component.sass'],
    imports: [
        NgTemplateOutlet,
        FormsModule,
        ReactiveFormsModule,
        Checkbox,
        Tag,
        MultiSelect,
        Select,
        ArrayValueSetFormComponent,
        InputText,
        TriStateCheckboxComponent,
        InputNumber,
        DhcpClientClassSetFormComponent,
        Button,
    ],
})
export class SharedParametersFormComponent<T extends { [K in keyof T]: AbstractControl<any, any> }> {
    /**
     * An array of server names for which the form is presented.
     *
     * The size of this array must match the number of the form
     * controls for each parameter in the form group. The server
     * names from this array as presented in the tags next to the
     * parameters' input elements.
     */
    servers = input<string[]>()

    /**
     * The form group including all parameters initialized.
     *
     * Use the {@link SubnetSetForm} to instantiate the form.
     */
    formGroup = input<FormGroup<T>>(null)

    /**
     * A list of selectable client classes.
     */
    clientClasses = input<SelectableClientClass[]>()

    /**
     * Returns the names of all parameters in the form group.
     */
    parameterNames = computed(() => {
        let names: string[] = []
        const formGroup = this.formGroup()
        if (!formGroup || !formGroup.controls) {
            return names
        }
        names = Object.keys(formGroup?.controls).filter((key) => !(formGroup.get(key) instanceof FormRecord))
        return names.sort()
    })

    /**
     * Returns a form group comprising the metadata and controls pertaining
     * to a given parameter.
     *
     * @param parameterName parameter name.
     * @returns A form group comprising the metadata and form controls.
     */
    getParameterFormControls(parameterName: string): UntypedFormGroup {
        return this.formGroup().get(parameterName) as UntypedFormGroup
    }

    /**
     * Checks if different controls for the parameters contain different values.
     *
     * It is used to detect if the parameter should be unlocked for editing
     * different values for different servers.
     *
     * @param parameterName parameter name.
     * @returns `true` if the parameter has different values, `false` otherwise.
     */
    hasDifferentValues(parameterName: string): boolean {
        let controls = this.getParameterFormControls(parameterName)
        return (
            controls &&
            (controls.get('values') as FormArray).controls.length > 1 &&
            (controls.get('values') as FormArray).controls
                .slice(1)
                .some((c) => c.value != (controls.get('values') as FormArray).controls[0].value)
        )
    }

    /**
     * Returns severity of a tag associating an input for a server.
     *
     * @param index server index in the {@link servers} array.
     * @returns `success` for the first server, `warning` for the second
     * server, `danger` for the third server, and 'info' for any other
     * server.
     */
    getServerTagSeverity(index: number): string {
        return getSeverityByIndex(index)
    }

    /**
     * Converts parameter names from camel case to long names.
     *
     * @param parameterName a name to be converted in camel case notation.
     * @returns converted name.
     */
    uncamelCase(parameterName: string): string {
        return uncamelCase(parameterName)
    }
}
