import { Component, computed, input, OnInit, signal, TemplateRef, inject } from '@angular/core'
import { AuthService } from '../auth.service'
import { JsonTreeComponent } from '../json-tree/json-tree.component'

/**
 * JSON Tree Component wrapper that minimizes the number of input
 * arguments (by hiding internal ones).
 * It also checks a user group to handle showing/hiding secrets.
 */
@Component({
    selector: 'app-json-tree-root',
    templateUrl: './json-tree-root.component.html',
    styleUrls: [],
    host: {
        // Disable full width expand and enable horizontal scrollbars when content is wider than parent container.
        style: 'display: inline-flex; max-width: 100%; overflow-x: auto',
    },
    imports: [JsonTreeComponent],
})
export class JsonTreeRootComponent implements OnInit {
    private auth = inject(AuthService)

    /**
     * Content of JSON viewer.
     * May be value of any type: primitive (string, number, boolean...), complex (dict, array, object).
     *
     * If it is null or undefined then it means that a proper object is not set yet
     * (for example component initialization in progress). In this case the viewer
     * displays loading indicator (spinner).
     */
    value = input<any>(null)

    /**
     * Sets the number of subnodes below which the parent node will be
     * initially opened. Use 'none' value for initially collapse all nodes
     * (except nodes with a single subnode), 'all' for initially expand all
     * nodes, or any positive number to specify an exact number of subnodes
     * to initially open the parent node.
     */
    autoExpand = input<'none' | 'all' | number>('none')

    /**
     * Complex nodes (as node of object or array) will be initially opened if number of
     * sub-keys is less or equal a returned value.
     *
     * Note: if node contains exactly one subnode then it is always opened.
     */
    autoExpandNodeCount = computed(() => {
        const autoExpand = this.autoExpand()
        if (autoExpand === 'none') {
            return 0
        } else if (autoExpand === 'all') {
            return Number.MAX_SAFE_INTEGER
        } else if (!isNaN(+autoExpand)) {
            return +autoExpand
        } else {
            return 50 // Default value
        }
    })

    /**
     * Set list of secret keys that values will hide using a placeholder.
     * It applies only to a leaf of the tree.
     */
    secretKeys = input<string[]>(['password', 'secret'])

    /**
     * Indicates if a secret should be shown after clicking on the placeholder.
     *
     * A signal() rather than a plain field: it's set once from
     * auth.hasPrivilege(), a synchronous but non-reactive service call, in
     * ngOnInit(). A computed() couldn't track that (there's no signal to
     * depend on), so the write needs to go through .set() on a genuine
     * writable signal for the template to see the update.
     */
    canShowSecrets = signal(false)

    /**
     * Allow render custom content (for example links, labels or glyphs) instead of
     * standard value for specific keys. Custom content is applied only for the leafs.
     */
    customValueTemplates = input<{ [key: string]: TemplateRef<{ key: string; value: string }> }>({})

    ngOnInit(): void {
        // Check if user can show the secrets
        this.canShowSecrets.set(this.auth.hasPrivilege('json-config-secret'))
    }
}
