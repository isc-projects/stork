import { KeyValue, NgClass, NgTemplateOutlet, SlicePipe, KeyValuePipe } from '@angular/common'
import { Component, computed, input, model, signal, TemplateRef } from '@angular/core'
import { Paginator } from '@openng/optimus-ui/paginator'
import { InputText } from '@openng/optimus-ui/inputtext'
import { IdentifierComponent } from '../identifier/identifier.component'

/**
 * Typing for page changed event of OptimusUI navigation.
 * OptimusUI doesn't contain specific type, but returns any.
 */
interface PageChangedEvent {
    /** Index of first record */
    first: number
    /** Number of rows to display in new page */
    rows: number
    /** Index of the new page */
    page: number
    /** Total number of pages */
    pageCount: number
}

/** Order key-value of array by index */
const arrayKeyValueComparator = (a: KeyValue<number, any>, b: KeyValue<number, any>) => a.key - b.key
/** Order key-value of object by key */
const objectKeyValueComparator = (a: KeyValue<string, any>, b: KeyValue<string, any>) => a.key.localeCompare(b.key)

/**
 * Component providing a general-purpose JSON viewer.
 *
 * The component presents data in tree form with nested, collapsible nodes.
 * It accepts any Javascript object, but was designed to work with plain
 * objects with JSON-subset member types.
 *
 * It supports vertically and horizontally large objects using pagination and lazy-loading.
 */
@Component({
    selector: 'app-json-tree',
    templateUrl: './json-tree.component.html',
    styleUrls: ['./json-tree.component.sass'],
    imports: [NgClass, NgTemplateOutlet, Paginator, InputText, SlicePipe, KeyValuePipe, IdentifierComponent],
})
export class JsonTreeComponent {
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
     * Current value key set via recursion.
     *
     * If it is null or undefined it is a top level component. In this case, the key elements are omitted.
     * This function must only be called internally via recursion.
     */
    key = input<any>(null)

    /**
     * Complex nodes (as node of object or array) will be initially opened if number of
     * sub-keys is less or equal @autoExpandMaxNodeCount value.
     *
     * 0 for disable. Number.MAX_SAFE_INTEGER for initially open all nodes.
     *
     * Note: if node contains exactly one subnode then it is always opened.
     */
    autoExpandMaxNodeCount = input<number>(0)

    /**
     * Force open node of this component.
     */
    forceOpenThisLevel = input<boolean>(false)

    /**
     * Counter of recursion level (0 is top). It is used to handle very nested
     * objects or cyclic objects.
     *
     * When recursion level is equal to @maxRecursionLevel then nested components
     * aren't rendered. User can force rendering next nested nodes -- via
     * onClickResetRecursionLevel() below, which is why this is a model()
     * rather than a plain input(): it's a genuine self-write, the same
     * category as ConfigCheckerPreferencePickerComponent's `loading`.
     */
    recursionLevel = model<number>(0)

    /**
     * Set list of secret keys that values will hide using a placeholder.
     * It applies only to a leaf of the tree.
     */
    secretKeys = input<string[]>(['password', 'secret'])

    /**
     * Default values match rules for host reservation identifiers.
     */
    private _identifierRules: { defaultHexFormat: boolean; key: string | RegExp }[] = [
        // Rules for standard Kea identifiers.
        { defaultHexFormat: true, key: 'hw-address' },
        { defaultHexFormat: true, key: 'duid' },
        { defaultHexFormat: true, key: 'client-id' },
        // Rule for other ID-ish identifiers than client-id, e.g., flex-id.
        { defaultHexFormat: false, key: /.*-id/ },
        // Rule for any hexadecimal strings.
        { defaultHexFormat: false, key: /0[xX][0-9a-fA-F]+/ },
    ]

    /**
     * Enable/disable showing a secret value after a click on the placeholder
     */
    canShowSecrets = input<boolean>(false)

    /**
     * Allow render custom content (for example links, labels or glyphs) instead of
     * standard value for specific keys. Custom content is applied only for the leafs.
     */
    customValueTemplates = input<{ [key: string]: TemplateRef<{ key: string; value: string }> }>({})

    /**
     * Number of children (subnodes).
     * Valid only for complex type of value(). Otherwise 0.
     *
     * A computed() resetting to 0 for non-complex values, rather than the
     * original setter's behavior of leaving it at whatever it was last
     * computed to be (the setter only updated it inside the `isComplex()`
     * branch). That "sticky" behavior wasn't meaningful -- the docs say
     * this is "valid only for complex type" -- and no test relies on a
     * non-zero stale value surviving a transition to a primitive; a pure
     * computed() can't replicate "keep the old value" anyway, since it has
     * no access to its own previous result.
     */
    totalChildrenCount = computed(() => (this.isComplex() ? Object.keys(this.value()).length : 0))

    /**
     * It specifies how subnodes are ordered.
     * Valid only for complex type of value(). For other types it is null.
     *
     * Arrays are ordered by index.
     * Rest of objects are ordered by key.
     */
    keyValueComparator = computed(() => {
        if (this.isArray()) {
            return arrayKeyValueComparator
        } else if (this.isObject()) {
            return objectKeyValueComparator
        }
        return null
    })

    /**
     * First child index to display using pagination.
     *
     * A signal(), not a plain field: mutated asynchronously from the
     * setTimeout() in onEnterJumpToPage() below, so it needs a genuine
     * writable signal for template reads to see the update -- same
     * category as AccessPointKeyComponent's `key`.
     */
    childStart = signal(0)

    /**
     * Maximal number of children (sub-nodes) to render.
     * If value() has more subnodes then paginator is shown.
     * Valid only for complex type of value().
     *
     * The default value of 60 seems sufficient to show most of the nodes
     * in Stork without pagination. The Kea configuration may have up to 55
     * top-level properties now (it may change in the future).
     *
     * No longer needs a getter/setter split now that it isn't backing an
     * @Input(): it never changes after construction, so a plain readonly
     * field is enough.
     */
    readonly childStep = 60

    /**
     * Number of end child (sub-node) to render.
     * Valid only for complex type of value().
     */
    childEnd = signal(this.childStep)

    /**
     * Indicate when next page of pagination is loaded after
     * click on paginator button or input page number in jump-to-page control.
     * Valid only for complex type of value() which number of children
     * exceeds childStep.
     *
     * This variable isn't used when component is loaded for the first time.
     */
    childrenLoading = signal(false)

    /**
     * Maximal number of recursions - nesting levels to render.
     * This value protects from infinite render cyclic object (which causes crash
     * or freeze the browser) or decrease performance on very nested objects.
     */
    private maxRecursionLevel = 50

    /**
     * Handle reset recursion button click event.
     * It causes that next @maxRecursionLevel nested
     * nodes will be rendered.
     */
    onClickResetRecursionLevel() {
        this.recursionLevel.set(0)
    }

    /**
     * Handle change page event of OptimusUI paginator.
     * It is used for paginate subnodes.
     * @param ev PageChangedEvent
     */
    onPageChildrenChanged(ev: PageChangedEvent) {
        this.onEnterJumpToPage(ev.page)
    }

    /**
     * Handle change page of number input (extra addon to OptimusUI paginator).
     * @page parameter may be raw user input then it needs to be parse.
     * This handler sets loading state of subnode elements and calculate
     * child limits to display.
     *
     * @param page number Requested page to display
     */
    onEnterJumpToPage(page: number) {
        // "Rows" is word used by OptimusUI.
        const rows = this.childStep
        const childCount = this.totalChildrenCount()

        // Page may come from a user input. Ensure it is not a floating point value.
        page = Math.round(page)

        // Check integer overflow. User may provide any number.
        const maxPage = Math.max(0, Math.ceil(childCount / rows) - 1)

        if (page > maxPage) {
            page = maxPage
        } else if (page < 0) {
            page = 0
        }

        // Calculate child limits
        let childStart = page * rows
        let childEnd = childStart + rows

        // Check if child limits exceed maximal or minimal number of children.
        if (childStart < 0) {
            childStart = 0
            childEnd = childStart + rows
        }
        if (childEnd > childCount) {
            childEnd = childCount
        }

        // Set loading state
        this.childrenLoading.set(true)

        // It must be delayed, because first should be set loading state
        // and next new subnodes should be render.
        // If both are in the same Angular "change" then loading state is loose.
        setTimeout(() => {
            this.childStart.set(childStart)
            this.childEnd.set(childEnd)
        }, 0)
    }

    /**
     * Handle rendering finish event.
     *
     * It is only used when a user changes the page using pagination. It isn't used
     * when children are rendered for the first time.
     */
    onFinishRenderChildren() {
        // This event is valid only when loading state is set.
        if (this.childrenLoading()) {
            // This event isn't handle exactly when rendering is finished
            // but when Angular for-loop of children components is finished.
            // It delay change of loading state. It will be done when current
            // Angular render-loop will be finished.
            setTimeout(() => {
                this.childrenLoading.set(false)
            })
        }
    }

    /**
     * Specifies when value to display value() is date
     */
    isDate(): boolean {
        return this.value() instanceof Date
    }

    /**
     * Specifies when a value to display value() has primitive type.
     *
     * Primitive is each type which isn't object (included array).
     * Primitives are: number, string, boolean, null, undefined,
     * but also date (object of Date).
     *
     * @returns boolean
     */
    isPrimitive(): boolean {
        if (this.isDate()) {
            return true
        }
        return this.value() !== Object(this.value())
    }

    /**
     * Specifies when value to display value() has complex type.
     *
     * Complex is any type which isn't primitive.
     * Complex are plain object, array, instance of class (excluded Date),
     *            function.
     * @returns boolean
     */
    isComplex(): boolean {
        return !this.isPrimitive()
    }

    /**
     * Specifies when value to display value() is array.
     * It implies that isComplex returns true.
     * @returns boolean
     */
    isArray(): boolean {
        return this.value() instanceof Array
    }

    /**
     * Specifies when value to display value() is array.
     * Strings will be display with quotes.
     * @returns boolean
     */
    isString(): boolean {
        return typeof this.value() === 'string'
    }

    /**
     * Specifies when value to display value() is number.
     */
    isNumber(): boolean {
        return typeof this.value() === 'number'
    }

    /**
     * Specifies when value to display value() is empty.
     * Empty may be only complex type. Empty contains no keys
     * (hidden, not enumerable keys aren't included).
     *
     * Empty will be displayed as primitive value, but with
     * specific brackets.
     *
     * Only complex types may be empty (primitive value isn't empty).
     *
     * @returns boolean
     */
    isEmpty(): boolean {
        return this.isComplex() && Object.keys(this.value()).length === 0
    }

    /**
     * Specifies when value to display value() is object.
     * @returns boolean
     */
    isObject(): boolean {
        return this.isComplex() && !this.isArray()
    }

    /**
     * Specifies when value to display value() is null or undefined.
     */
    isNullOrUndefined(): boolean {
        return this.value() == null
    }

    /**
     * Specifies if this component instance represents a root level.
     *
     * The root level component isn't nested in other json-tree-components.
     * and has no key. There must be exactly one root level component instance
     * in the JSON viewer. All sub-nodes must have keys.
     *
     * The root level component can't be collapsed.
     *
     * @returns boolean value indicating if the component represents the root
     *          level.
     */
    isRootLevel(): boolean {
        return !this.key()
    }

    /**
     * Specifies when the node represented by this component instance has a value.
     *
     * It is intended for handling non-initialized viewer state,
     * when parent component has not fetched the value yet.
     *
     * @returns true if the node represented by this component instance has been
     *          assigned.
     */
    hasAssignedValue(): boolean {
        return !this.isRootLevel() || !this.isNullOrUndefined()
    }

    /**
     * Specifies when current level should be initially opened.
     *
     * The node state is managed internally by HTML, but initial state may
     * be opened or closed.
     *
     * Node is initially opened if it is forced by parent component
     * (when current node has no siblings) or the number of children is
     * less or equal autoExpandMaxNodeCount().
     *
     * Top level is always initially opened, but it is never indented
     * and cannot be collapsed.
     *
     * @returns true if the node is initially opened.
     */
    isInitiallyOpened(): boolean {
        return this.forceOpenThisLevel() || this.totalChildrenCount() <= this.autoExpandMaxNodeCount()
    }

    /**
     * Specifies when the value to display is corrupted.
     *
     * When a node is corrupted its key is marked with a red wave.
     *
     * This is an experimental function and may result in false alarms.
     * It is intended to help find places when a value was manually
     * edited and some characters (like quotes) were lost.
     *
     * Node is corrupted when:
     * For string:
     *     - A number of open and close curly or square brackets aren't the same.
     *     - A number of single or double quotes is odd.
     * For arrays:
     *     - Items have different types.
     *
     * @returns true if the node value is considered corrupted.
     */
    isCorrupted(): boolean {
        const value = this.value()
        if (typeof value === 'string') {
            const parityTestBrackets = [
                ['{', '}'],
                ['[', ']'],
            ]
            const parityTestItems = ['"', `'`]
            const characters = [...parityTestItems, ...([] as string[]).concat(...parityTestBrackets)]
            const countDict = {}

            // Count specific characters
            for (const c of value) {
                if (characters.indexOf(c) !== -1) {
                    if (!countDict.hasOwnProperty(c)) {
                        countDict[c] = 0
                    }
                    countDict[c] += 1
                }
            }

            // Check if any bracket has no pair
            return (
                parityTestBrackets.some(
                    ([left, right]) => countDict[left] !== countDict[right]
                    // check if each item isn't pair
                ) || parityTestItems.some((item) => countDict[item] % 2 === 1)
            )
        } else if (value instanceof Array && value.length > 0) {
            const referenceType = typeof value[0]
            return value.some((v) => typeof v !== referenceType)
        }
        return false
    }

    /**
     * Specifies when recursion level is reached.
     *
     * It is used to avoid performance problems on cyclic objects.
     *
     * @returns true if recursion level was reached.
     */
    isRecursionLevelReached(): boolean {
        return this.recursionLevel() >= this.maxRecursionLevel
    }

    /**
     * Specifies when the value is a secret and should be hidden using a placeholder.
     */
    isSecret(): boolean {
        return this.secretKeys().includes(this.key())
    }

    /**
     * Specifies when the value is an identifier and should be displayed using
     * an identifier component.
     * Only string values are treated as identifiers.
     */
    isIdentifier(): boolean {
        return typeof this.value() === 'string' && this.identifierRule() != null
    }

    /**
     * The identifier rule for the current key or null if there is no
     * such rule.
     */
    identifierRule = computed<{ defaultHexFormat: boolean; key: string | RegExp } | null>(() => {
        const currentKey = this.key()
        return (
            this._identifierRules.find(({ key }) => {
                if (typeof key === 'string') {
                    return key === currentKey
                } else {
                    return key.test(currentKey)
                }
            }) || null
        )
    })

    /**
     * Specifies when the value of leaf should be rendered using custom template
     *
     * @returns true if the value should be rendered using custom template
     */
    hasCustomValueTemplate(): boolean {
        return this.key() in this.customValueTemplates()
    }

    /**
     * Specifies when value to display has only one child.
     *
     * Only complex type value can have a single child.
     *
     * @returns true if the node has a single child.
     */
    hasSingleChild(): boolean {
        return this.totalChildrenCount() === 1
    }

    /**
     * Specifies when the node has too many children to display at once.
     *
     * @returns true if the value has to be paginated.
     */
    hasPaginateChildren(): boolean {
        return this.totalChildrenCount() > this.childStep
    }

    /**
     * Specifies if the paginated children of the component are loading.
     *
     * @returns true if the paginated children are loading.
     */
    areChildrenLoading() {
        return this.childrenLoading()
    }
}
