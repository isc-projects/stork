import { Component, computed, input, OnInit } from '@angular/core'
import { UntypedFormControl, FormsModule, ReactiveFormsModule } from '@angular/forms'
import { SelectableClientClass } from '../forms/selectable-client-class'
import { AutoCompleteCompleteEvent, AutoComplete } from '@openng/optimus-ui/autocomplete'
import { FloatLabel } from '@openng/optimus-ui/floatlabel'
import { NgTemplateOutlet } from '@angular/common'
import { generateUUID } from '../utils'

/**
 * A component providing a "chips" input box to specify client classes
 * for a host reservation.
 *
 * The client classes can be typed directly in the input box or they
 * can be selected from a sorted list of classes specified as component's
 * parameter.
 */
@Component({
    selector: 'app-dhcp-client-class-set-form',
    templateUrl: './dhcp-client-class-set-form.component.html',
    styleUrls: ['./dhcp-client-class-set-form.component.sass'],
    imports: [AutoComplete, FormsModule, ReactiveFormsModule, FloatLabel, NgTemplateOutlet],
})
export class DhcpClientClassSetFormComponent implements OnInit {
    /**
     * A form bound to the "chips" input box holding the list of selected
     * class names.
     */
    classFormControl = input.required<UntypedFormControl>()

    /**
     * Specifies whether the component should show a floating placeholder
     * displaying an advisory information.
     */
    floatingPlaceholder = input<boolean>(true)

    /**
     * Generated input box identifier.
     */
    inputId: string

    /**
     * Unordered list of classes that can be selected in the overlay.
     */
    clientClasses = input<SelectableClientClass[]>(null)

    /**
     * A sorted list of classes that can be selected in the overlay.
     *
     * A computed() rather than the original setter's approach of sorting
     * clientClasses in place and assigning the same array reference: that
     * mutated the caller's array as a side effect, which isn't safe inside
     * a computed() (its function may re-run for consistency checks, and
     * shouldn't have side effects). This sorts a copy instead -- no test
     * relied on the original array being mutated in place.
     */
    sortedClientClasses = computed(() => {
        const clientClasses = this.clientClasses()
        if (!clientClasses) {
            return []
        }
        return [...clientClasses].sort((c1, c2) => c1.name.localeCompare(c2.name))
    })

    /**
     * A list of classes to be displayed as suggested options in OptimusUI AutoComplete input component.
     */
    classesSuggestions: any[] | undefined

    /**
     * A component lifecycle hook executed when the component is initialized.
     *
     * It sorts the list of client classes specified as an input.
     */
    ngOnInit(): void {
        this.inputId = generateUUID()
    }

    /**
     * Prepares a list of classes to be displayed as suggested options in OptimusUI AutoComplete input component.
     * @param event AutoComplete event received
     */
    prepareClasses(event: AutoCompleteCompleteEvent) {
        this.classesSuggestions = [
            ...this.sortedClientClasses()
                .filter((c) => c.name.indexOf(event.query) !== -1)
                .map((c) => c.name),
        ]

        const query = event.query.trim()
        if (query && !this.classesSuggestions.includes(query)) {
            this.classesSuggestions = [query, ...this.classesSuggestions]
        }
    }
}
