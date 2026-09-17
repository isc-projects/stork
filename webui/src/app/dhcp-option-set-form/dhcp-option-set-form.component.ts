import { Component, forwardRef, input, output } from '@angular/core'
import { UntypedFormArray, FormsModule, ReactiveFormsModule } from '@angular/forms'

import { Button } from '@openng/optimus-ui/button'
import { DhcpOptionFormComponent } from '../dhcp-option-form/dhcp-option-form.component'
import { SelectableClientClass } from '../forms/selectable-client-class'

/**
 * A component aggregating multiple forms for editing DHCP option information.
 *
 * It maintains a form array for DHCP options. For each array item it displays
 * the DhcpOptionFormComponent. It also exposes a button to add more DHCP
 * options.
 */
@Component({
    selector: 'app-dhcp-option-set-form',
    templateUrl: './dhcp-option-set-form.component.html',
    styleUrls: ['./dhcp-option-set-form.component.sass'],
    imports: [FormsModule, ReactiveFormsModule, Button, forwardRef(() => DhcpOptionFormComponent)],
})
export class DhcpOptionSetFormComponent {
    /**
     * Sets the options universe: DHCPv4 or DHCPv6.
     */
    v6 = input<boolean>(false)

    /**
     * A list of known client classes offered as suggestions.
     */
    clientClasses = input<SelectableClientClass[]>([])

    /**
     * An array holding form groups for each embedded DHCP option form.
     */
    formArray = input.required<UntypedFormArray>()

    /**
     * Nesting level of edited options in this component.
     * It is set to 0 for top-level options. It is set to 1 for
     * sub-options belonging to the top-level options, etc.
     */
    nestLevel = input<number>(0)

    /**
     * Option space the options belong to.
     *
     * It is used to find the definitions of the selected options.
     */
    optionSpace = input<string | null>(null)

    /**
     * An event emitter sending an event when user adds a new option.
     */
    optionAdd = output<void>()

    /**
     * Notifies a parent component to create new option form group.
     */
    notifyOptionAdded(): void {
        this.optionAdd.emit()
    }

    /**
     * Deletes an option from the array on child component's request.
     *
     * @param index index of an option to be removed.
     */
    onOptionDelete(index: number): void {
        // Removing an array element means removing an instance of the
        // app-dhcp-option-form. It comprises the components that mark
        // the form as 'touched' during destroy. Thus, we mark the array
        // touched on our own to work around the problem of "expression
        // has changed after it was checked". Marking it as touched
        // guarantees that the touched state won't change during the component
        // redraw. We have no other control over it because it stems from
        // the OptimusUI implementation.
        this.formArray().markAsTouched()
        this.formArray().removeAt(index)
    }
}
