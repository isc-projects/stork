import { Component, input, ViewChild } from '@angular/core'

import { Popover } from '@openng/optimus-ui/popover'
import { Button } from '@openng/optimus-ui/button'
import { NgStyle } from '@angular/common'

/**
 * Component displaying help box for widgets.
 *
 * It displays question mark icon. When this icon is clicked
 * then a help box is presented.
 */
@Component({
    selector: 'app-help-tip',
    templateUrl: './help-tip.component.html',
    styleUrls: ['./help-tip.component.sass'],
    imports: [Button, Popover, NgStyle],
})
export class HelpTipComponent {
    /**
     * View child Popover component.
     */
    @ViewChild('po') popover: Popover

    /**
     * Target component to align the popover of the help-tip.
     */
    target = input<any>()

    /**
     * Subject for which the help box is generated.
     */
    subject = input.required<string>()

    /**
     * Width of the help box.
     */
    width = input<string>('20vw')

    /**
     * A class for icon with question mark.
     */
    variant = input<'big' | ''>('')

    /**
     * Custom button style.
     */
    helpTipButton = {
        root: {
            lgFontSize: '2rem',
        },
        colorScheme: {
            dark: {
                root: {
                    textPrimaryColor: '{primary.300}',
                    textPrimaryHoverBackground: '{primary.900}',
                },
            },
        },
    }

    /** Show/hide the help tip content. */
    togglePopover(ev) {
        ev.stopPropagation()
        this.popover.toggle(ev, this.target())
    }
}
