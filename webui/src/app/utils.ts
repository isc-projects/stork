import { IPv6, collapseIPv6Number } from 'ip-num'
import { gt, lt, valid } from 'semver'
import { AnyDaemon, Bind9Daemon, KeaDaemon, PdnsDaemon } from './backend'
import { Severity } from './version.service'

/**
 * A date-like value accepted by the date-time formatting functions: a Date
 * object, a date-time string (e.g., in the ISO 8601 format), or epoch time in
 * milliseconds.
 */
export type DateTimeInput = Date | string | number

/**
 * Formats the date-like object as local date-time string in the
 * YYYY-MM-DD HH:mm:ss format (YYYY-MM-DD HH:mm:ss.SSS with milliseconds).
 * The browser's time zone is used.
 * @param d Date object, date-time string, or epoch time in milliseconds
 * @param milliseconds boolean flag indicating if the milliseconds should be included in the formatted string
 * @returns formatted string on success, otherwise stringified @d
 */
export function datetimeToLocal(d: DateTimeInput | null | undefined, milliseconds = false): string | null {
    if (d == null) {
        // given d is either null or undefined
        return null
    }

    const date = d instanceof Date ? d : new Date(d)
    if (isNaN(date.getTime())) {
        // if it cannot be parsed to datetime, simply return string representation
        return d.toString()
    }

    let formatted =
        `${leftZeroPadding(date.getFullYear(), 4)}-${leftZeroPadding(date.getMonth() + 1)}-${leftZeroPadding(date.getDate())} ` +
        `${leftZeroPadding(date.getHours())}:${leftZeroPadding(date.getMinutes())}:${leftZeroPadding(date.getSeconds())}`
    if (milliseconds) {
        formatted += `.${leftZeroPadding(date.getMilliseconds(), 3)}`
    }

    return formatted
}

/**
 * Left-pads given number with zeros and returns it as string.
 * @param value numeric value to be padded
 * @param length a length that returned string is supposed to reach after padding; defaults to 2
 */
export function leftZeroPadding(value: number, length = 2): string {
    return value.toString().padStart(length, '0')
}

/**
 * Converts epoch time to local time.
 *
 * @param epochTime epoch time in seconds. If the value is a float, the fractional part is treated as milliseconds
 * @param milliseconds boolean flag indicating if the milliseconds should be included in the formatted string
 * @returns Human readable local time.
 */
export function epochToLocal(epochTime: number, milliseconds = false) {
    // Date constructor takes epoch time in milliseconds.
    const d = new Date(Math.floor(epochTime * 1000))
    return datetimeToLocal(d, milliseconds)
}

/**
 * Map of Golang-style duration units to human-readable units.
 */
const durationUnits: Record<string, string> = {
    s: 'second',
    m: 'minute',
    h: 'hour',
    d: 'day',
    y: 'year',
    ms: 'millisecond',
    µs: 'microsecond',
    ns: 'nanosecond',
}

/**
 * Formats the duration into a human-readable string.
 *
 * @param value Either a number (seconds) or a string in the format of "1h2m3.4567s".
 * @param short boolean flag indicating if the duration should be output
 *              using short (if true) or long format (if false).
 * @param fractionalDigits Maximum number of fractional digits to display.
 * @returns formatted string in the format of "1 hour 2 minutes 3.4 seconds"
 */
export function durationToString(value: number | string, short = false, fractionalDigits = 1) {
    if (value == null) {
        return value
    }

    let durationStr: string
    // If value is a number, convert it to seconds
    if (typeof value === 'number') {
        const years = Math.floor(value / (365 * 24 * 60 * 60))
        value %= 365 * 24 * 60 * 60
        const days = Math.floor(value / (24 * 60 * 60))
        value %= 24 * 60 * 60
        const hours = Math.floor(value / (60 * 60))
        value %= 60 * 60
        const minutes = Math.floor(value / 60)
        value %= 60
        const seconds = value
        const parts = []

        if (years > 0) {
            parts.push(`${years}y`)
        }
        if (days > 0) {
            parts.push(`${days}d`)
        }
        if (hours > 0) {
            parts.push(`${hours}h`)
        }
        if (minutes > 0) {
            parts.push(`${minutes}m`)
        }
        if (seconds > 0 || parts.length === 0) {
            parts.push(`${seconds}s`)
        }
        durationStr = parts.join('')
    } else {
        durationStr = value
    }

    const numbers: number[] = []
    const units: string[] = []

    const digits = []
    for (let i = 0; i < durationStr.length; i++) {
        const c = durationStr[i]
        if ((c >= '0' && c <= '9') || c === '.') {
            digits.push(c)
        } else {
            let unit = c
            const nextChar = durationStr[i + 1]
            if (nextChar === 's') {
                unit += nextChar
                i++
            }

            if (digits.length > 0) {
                numbers.push(parseFloat(digits.join('')))
                digits.length = 0
            }
            units.push(unit)
        }
    }

    const strings = []
    for (let i = 0; i < numbers.length; i++) {
        const number = numbers[i]
        const unit = units[i]

        if (number === 0) {
            continue
        }

        const numberString = !Number.isInteger(number) ? number.toFixed(fractionalDigits) : number.toString()

        if (short) {
            strings.push(`${numberString}${unit}`)
        } else {
            let unitString = durationUnits[unit] || unit
            if (!!durationUnits[unit] && number !== 1) {
                unitString += 's'
            }
            strings.push(`${numberString} ${unitString}`)
        }
    }

    if (strings.length === 0) {
        return short ? '0s' : '0 seconds'
    }

    return strings.join(' ')
}

/**
 * Present count in human readable way ie. big numbers get unit, e.g. 102.3 M
 * instead of 102342543.
 * @param count Count to format - any object convertible to big integer.
 * @param baseUnit Unit to append to the formatted count (e.g. 'B/s').
 */
export function humanCount(count: string | bigint | number, baseUnit: string = '') {
    if (count == null || (typeof count !== 'number' && typeof count !== 'bigint') || Number.isNaN(count)) {
        return count + '' // Casting to string safe for null and undefined
    }

    // Decrease the input number to the safe range for the standard numeric type.
    let exponent = 0
    if (typeof count === 'bigint') {
        while (count > BigInt(Number.MAX_SAFE_INTEGER)) {
            count /= BigInt(1000)
            exponent += 3
        }
    }

    // Convert the count to a standard number.
    count = Number(count)

    const units = ['', 'k', 'M', 'G', 'T', 'P', 'E', 'Z', 'Y']

    // ~~number is the fastest way to truncate mantissa (fractional part).
    while (count >= 1000 && ~~(exponent / 3) < units.length - 1) {
        count /= 1000
        exponent += 3
    }

    const countStr = count.toFixed(exponent >= 3 ? 1 : 0)
    return countStr + units[~~(exponent / 3)] + baseUnit
}

/**
 * Builds a URL for a Grafana dashboard.
 *
 * @param grafanaBaseUrl the base URL of the Grafana instance
 * @param dashboardId the UID of the dashboard from the Grafana configuration
 * @param subnetId Kea subnet ID
 * @param instance The Stork agent hostname, same as configured in the Prometheus YAML (without port).
 * @returns A link to the Grafana dashboard with the given ID and optional query parameters or an empty string if the base URL or dashboard ID is missing.
 */
export function getGrafanaUrl(
    grafanaBaseUrl: string,
    dashboardId: string,
    subnetId?: string,
    instance?: string
): string {
    if (!grafanaBaseUrl || !dashboardId) {
        return ''
    }

    if (!grafanaBaseUrl.endsWith('/')) {
        grafanaBaseUrl += '/'
    }

    if (instance) {
        // TODO: The port should not be hardcoded. It must be the same as the
        // port used by the Stork Agent for the Prometheus exporter.
        instance += ':9547'
    }

    const url = new URL(`./d/${dashboardId}/`, grafanaBaseUrl)

    const sp = new URLSearchParams()
    if (subnetId) {
        sp.append('var-subnet', subnetId)
    }
    if (instance) {
        sp.append('var-instance', instance)
    }
    const spStr = sp.toString()
    let urlStr = url.href
    if (spStr) {
        urlStr += '?' + spStr
    }
    return urlStr
}

/**
 * Builds a tooltip explaining what the link is for.
 * @param subnet an identifier of the subnet
 * @param machine an identifier of the machine the subnet is configured on
 */
export function getGrafanaSubnetTooltip(subnet: number, machine: string) {
    return 'See statistics for subnet ' + subnet + ' on machine ' + machine + ' in Grafana.'
}

/**
 * Extract key:val pairs, is:<flag> and not:<flag> from search text
 * and prepare query params dict. Accepts the keys of the numeric values and
 * boolean flags. The numeric values are converted to numbers, the flags to
 * boolean values. The rest of the text is stored under the 'text' key.
 * @param text search text
 * @param numericKeys keys of the numeric values
 * @param flags keys of the boolean flags
 */
export function extractKeyValsAndPrepareQueryParams<T extends { text?: string }>(
    text: string,
    numericKeys: (keyof T)[],
    flags?: (keyof T)[]
): Partial<{ [key in keyof T]: T[key] }> {
    // find all occurrences key:val in the text
    const re = /(\w+):(\w*)/g
    const matches = []
    let match = re.exec(text)
    while (match !== null) {
        matches.push(match)
        match = re.exec(text)
    }

    // reset query params
    const queryParams: Partial<T> = {}

    // go through all matches and...
    for (const m of matches) {
        let found = false

        // look for keys
        for (const key of numericKeys) {
            if (m[1] !== key) {
                continue
            }
            found = true
            const value = parseInt(m[2])
            queryParams[m[1]] = isNaN(value) ? null : value
            break
        }

        // look for flags
        if (flags && !found) {
            for (const flag of flags) {
                if (m[2] !== flag) {
                    continue
                }
                found = true
                let value: boolean = null
                if (m[1] === 'is') {
                    value = true
                } else if (m[1] === 'not') {
                    value = false
                }
                queryParams[m[2]] = value
            }
        }

        // if found match then remove it from text
        if (found) {
            text = text.replace(m[0], '')
        }
    }

    text = text.trim()
    if (text) {
        queryParams.text = text
    }

    return queryParams
}

/**
 * Returns boolean value indicating if there is an issue with communication
 * with the given daemon
 *
 * @param daemon data structure holding the information about the daemon.
 *
 * @return true if there is a communication problem with the daemon,
 *         false otherwise.
 */
export function daemonStatusErred(daemon: PdnsDaemon | Bind9Daemon | KeaDaemon) {
    return ['agentCommErrors', 'caCommErrors', 'daemonCommErrors', 'statsCommErrors'].some(
        (errorType) => (daemon as any)[errorType] && (daemon as any)[errorType] > 0
    )
}

/**
 * Returns the CSS class to display the icon to be used to indicate daemon status
 *
 * The icon selected depends on whether the daemon is active or not
 * active and whether there is a communication with the daemon or
 * not.
 *
 * @param daemon data structure holding the information about the daemon.
 *
 * @returns ban icon if the daemon is not active, times icon if the daemon
 *  should be active but the communication with it is broken, the exclamation
 *  mark if the daemon is active but errors are observed and
 *  check icon if the communication with the active daemon is ok.
 */
export function daemonStatusIconClass(daemon: AnyDaemon) {
    if (!daemon.monitored) {
        return 'pi pi-ban icon-not-monitored'
    }
    if (!daemon.active) {
        return 'pi pi-times text-red-500'
    }
    if (
        (daemon.daemonCommErrors ?? 0) +
            (daemon.agentCommErrors ?? 0) +
            (daemon.caCommErrors ?? 0) +
            (daemon.statsCommErrors ?? 0) >
        0
    ) {
        return 'pi pi-exclamation-triangle text-orange-400'
    }
    return 'pi pi-check text-green-500'
}

/**
 * Returns tooltip for the icon presented for the daemon status
 *
 * @param daemon data structure holding the information about the daemon.
 *
 * @returns Tooltip as text. It includes hints about the communication
 *          problems when such problems occur, e.g. it includes the
 *          hint whether the communication is with the agent or daemon.
 */
export function daemonStatusIconTooltip(daemon: PdnsDaemon | Bind9Daemon | KeaDaemon) {
    if (!daemon.monitored) {
        return 'Monitoring of this daemon has been disabled. It can be enabled on the daemon tab on the Kea Daemons page.'
    }
    if (daemon.agentCommErrors && daemon.agentCommErrors > 0) {
        return (
            'Communication with the Stork Agent on this machine ' +
            'is broken. The last ' +
            daemon.agentCommErrors +
            ' attempt(s) to ' +
            'communicate with the agent failed. Please make sure ' +
            'that the agent is up on this machine and that the firewall ' +
            'settings permit communication with the agent.'
        )
    }
    const caCommErrors = (daemon as KeaDaemon).caCommErrors
    if (caCommErrors && caCommErrors > 0) {
        return (
            'Communication with the Kea Control Agent on this machine ' +
            'is broken. The Stork Agent appears to be working, but the ' +
            'Kea CA is down or returns errors. The last ' +
            caCommErrors +
            ' attempt(s) to communicate with the Kea CA failed. Please ' +
            'make sure that Kea CA is up and that the firewall settings permit ' +
            'communication between the Stork Agent and Kea CA running ' +
            'on this machine.'
        )
    }
    if (daemon.daemonCommErrors && daemon.daemonCommErrors > 0) {
        return (
            'Communication with the daemon on this machine ' +
            'is broken. The Stork Agent and Kea Control Agent appear to ' +
            'be working, but the daemon behind it is not responding or ' +
            'responds with errors. The last ' +
            daemon.daemonCommErrors +
            ' attempt(s) to communicate with the daemon failed. Please ' +
            'make sure that the daemon is up and is reachable.'
        )
    }
    const statsCommErrors = (daemon as Bind9Daemon).statsCommErrors
    if (statsCommErrors && statsCommErrors > 0) {
        return (
            'Communication with the BIND 9 statistics endpoint is broken. The ' +
            'Stork Agent appears to be working, but the BIND 9 statistics channel ' +
            'seems to be unreachable or is responding with errors. The last ' +
            statsCommErrors +
            ' attempt(s) to communicate with the BIND 9 daemon over ' +
            'the statistics channel failed.'
        )
    }
    return 'Communication with the daemon is OK.'
}

/**
 * Copy text to clipboard.
 *
 * @param textEl instance of the DOM entity the text will be copied from.
 */
export function copyToClipboard(textEl: HTMLInputElement | HTMLTextAreaElement) {
    textEl.select()
    document.execCommand('copy')
    textEl.setSelectionRange(0, 0)
}

/**
 * Clamps number within the inclusive lower and upper bounds.
 *
 * @param value number to clamp
 * @param lower lower clamp bound
 * @param upper upper clamp bound
 *
 * @returns Clamped value to given range
 */
export function clamp(value: number, lower: number, upper: number): number {
    return Math.min(upper, Math.max(value, lower))
}

/**
 * Converts a text into a string of hexadecimal digits.
 *
 * @param s text to convert.
 * @param separator separator to use between groups of digits.
 * @returns converted string.
 */
export function stringToHex(s: string, separator = ':'): string {
    let output = []
    for (let i = 0; i < s.length; i++) {
        const hex = Number(s.charCodeAt(i)).toString(16)
        output.push(hex)
    }
    return output.join(separator)
}

/** General purpose function to extract an error message from object. */
export function getErrorMessage(err: any): string {
    if (err.error && err.error.message) {
        return err.error.message
    }
    if (err.statusText) {
        return err.statusText
    }
    if (err.status) {
        return `status: ${err.status}`
    }
    if (err.message) {
        return err.message
    }
    if (err.cause) {
        return err.cause
    }
    if (err.name) {
        return err.name
    }
    return err.toString()
}

/**
 * Returns the short representation of the excluded prefix.
 * The common octet pairs with the main prefix are replaced by ~.
 *
 * E.g.: for the 'fe80::/64' main prefix and the 'fe80:42::/80' excluded
 * prefix the short form is: '~:42::/80'.
 *
 * It isn't any well-known convention, just a simple idea to limit the
 * length of the bar.
 */
export function formatShortExcludedPrefix(prefix: string, excludedPrefix: string | null): string {
    if (!excludedPrefix) {
        return ''
    }

    // Split the network and length.
    let tokens = prefix.split('/')
    let baseNetwork = tokens[0]
    let [excludedNetwork, excludedLen] = excludedPrefix.split('/')

    let baseNetworkObj = IPv6.fromString(baseNetwork)
    let excludedNetworkObj = IPv6.fromString(excludedNetwork)

    baseNetwork = collapseIPv6Number(baseNetworkObj.toString())
    excludedNetwork = collapseIPv6Number(excludedNetworkObj.toString())

    // Trim the trailing double colon.
    if (baseNetwork.endsWith('::')) {
        baseNetwork = baseNetwork.slice(0, baseNetwork.length - 1)
    }

    // Check if the excluded prefix starts with the base prefix.
    // It should be always true for valid data.
    if (excludedNetwork.startsWith(baseNetwork)) {
        // Replace the common part with ~.
        excludedNetwork = excludedNetwork.slice(baseNetwork.length)
        return `~:${excludedNetwork}/${excludedLen}`
    }

    // Fallback to full excluded prefix.
    return excludedPrefix
}
/**
 * Constructs the base API URL by combining the global base URL from the
 * base HTML tag with the API URL provided in the Angular configuration.
 * It allows to configure the base URL in a single place (index.html) without
 * rebuilding the application.
 */
export function getBaseApiPath(apiUrl: string) {
    // Check if the API path is not relative to root.
    if (apiUrl.includes('://')) {
        // Contains protocol.
        return apiUrl
    }

    const baseElements = document.getElementsByTagName('base')
    if (baseElements.length === 0) {
        return apiUrl
    }

    let baseHref = baseElements[0].href
    if (baseHref.endsWith('/')) {
        baseHref = baseHref.slice(0, -1)
    }
    if (apiUrl.startsWith('/')) {
        apiUrl = apiUrl.slice(1)
    }
    return baseHref + '/' + apiUrl
}

/**
 * Mock of the Angular ParamMap class.
 */
export class MockParamMap {
    constructor(private entries?: Record<string, string | string[]>) {}

    /**
     * Returns the value of the parameter with the given name.
     * @param name name of the parameter to be retrieved.
     * @returns the value of the parameter or null if not found.
     */
    get(name: string): string | null {
        if (!this.entries?.[name]) {
            return null
        }

        if (Array.isArray(this.entries[name])) {
            return this.entries[name][0]
        }
        return this.entries[name] as string
    }

    /**
     * Returns the values of the parameter with the given name.
     * @param name name of the parameter to be retrieved.
     * @returns the values of the parameter or null if not found.
     */
    getAll(name: string): string[] {
        if (!this.entries?.[name]) {
            return []
        }

        if (Array.isArray(this.entries[name])) {
            return this.entries[name]
        }
        return [this.entries[name] as string]
    }

    /**
     * Returns the value of the parameter with the given name.
     * @param name name of the parameter to be retrieved.
     * @returns the value of the parameter or null if not found.
     */
    has(name: string): boolean {
        return this.entries?.hasOwnProperty(name) ?? false
    }

    /**
     * Returns all names of the parameters.
     */
    get keys(): string[] {
        return this.entries ? Object.keys(this.entries) : []
    }
}

/**
 * Converts parameter names from camel case to long names.
 *
 * The words in the long names begin with upper case and are separated with
 * space characters. For example: 'cacheThreshold' becomes 'Cache Threshold'.
 *
 * It also handles several special cases. When the converted name begins with
 * underscore character, it is removed. When one of the words in the name
 * is one of the following: `id`, `na`, `pd`, `ip`, it is converted to
 * upper case: `ID`, `NA`, `PD`, `IP`. It handles plural forms as well,
 * i.e. `ids`, `nas`, `pds`, `ips` are converted to `IDs`, `NAs`, `PDs`, `IPs`.
 *
 * When the name contains `ddns`, it is converted to `DDNS`. If it contains `dhcp`,
 * it is converted to `DHCP`.
 *
 * The case of the converted special case strings is ignored.
 *
 * @param key a name to be converted in camel case notation.
 * @returns converted name.
 */
export function uncamelCase(key: string): string {
    let text = key.trim().replace(/_/g, '')
    if (text.length === 0) {
        return key
    }
    text = text.replace(/([A-Z]+)/g, ' $1')
    text = text.replace(/ddns/gi, 'DDNS')
    text = text.replace(/dhcp/gi, 'DHCP')
    text = text.replace(/\bpd(s)?\b/gi, 'PD$1')
    text = text.replace(/\bna(s)?\b/gi, 'NA$1')
    text = text.replace(/\bip(s)?\b/gi, 'IP$1')
    text = text.replace(/\bid(s)?\b/gi, 'ID$1')
    text = text.charAt(0).toUpperCase() + text.slice(1)
    return text
}

/**
 * Converts a parameter name from JSON notation with hyphens to camel case.
 *
 * It removes hyphens and replaces them with spaces. All words following
 * the hyphens are converted to begin with a capital letter.
 *
 * @param key a name to be converted from JSON notation to camel case.
 * @returns converted name.
 */
export function unhyphen(key: string): string {
    let text = key.trim().replace(/-/g, ' ')
    if (text.length === 0) {
        return key
    }
    let position = 0
    while (position >= 0) {
        position = text.indexOf(' ', position)
        if (position >= 0 && position < text.length - 1) {
            text = text.slice(0, position) + text.charAt(position + 1).toUpperCase() + text.slice(position + 2)
        }
    }
    return text
}

/**
 * Returns severity as text for an index.
 *
 * It is useful in cases when there are several managed servers indexed
 * with numbers. To visually distinguish the servers we sometimes use
 * tags that are colored using severity.
 *
 * @param index an index.
 * @returns `success` for 0, `warning` for 1, `danger` for 2, and 'info'
 * for any other.
 */
export function getSeverityByIndex(index: number): string {
    switch (index) {
        case 0:
            return 'success'
        case 1:
            return 'warn'
        case 2:
            return 'danger'
        default:
            return 'info'
    }
}

/**
 * Returns a string comprising a count and a noun in the plural or
 * singular form, depending on the count.
 *
 * @param count a number of counted items
 * @param noun a noun
 * @param postfix a postfix to be appended to the noun in the plural form
 * @returns formatted noun.
 */
export function formatNoun(count: number, noun, postfix: string): string {
    if (Math.abs(count) != 1) {
        return `${count} ${noun}${postfix}`
    }
    return `${count} ${noun}`
}

/**
 * Deeply copies the object.
 *
 * The copied object must be convertible to JSON.
 *
 * @param obj object to be copied.
 * @returns copied object.
 */
export function deepCopy<T>(obj: T): T {
    return JSON.parse(JSON.stringify(obj))
}

/**
 * Returns friendly daemon name.
 *
 * @param daemonName daemon name from the structures returned by the server.
 * @returns Friendly daemon name.
 */
export function daemonNameToFriendlyName(daemonName: string): string {
    switch (daemonName) {
        case 'dhcp4':
            return 'DHCPv4'
        case 'dhcp6':
            return 'DHCPv6'
        case 'd2':
            return 'DDNS'
        case 'ca':
            return 'CA'
        case 'netconf':
            return 'NETCONF'
        case 'named':
            return 'named'
        case 'pdns':
            return 'pdns_server'
        case null:
        case undefined:
            return daemonName
        default:
            return !!daemonName ? daemonName[0].toUpperCase() + daemonName.slice(1) : ''
    }
}

/**
 * Given an array of semantic versions returns the earliest and the latest
 * version from the array.
 *
 * It excludes invalid versions.
 *
 * @param versions semantic versions in no particular order.
 * @returns The earliest and the latest version, or null if there are no valid versions.
 */
export function getVersionRange(versions: string[]): [string, string] | null {
    const validVersions = versions.filter((v) => valid(v))
    if (validVersions.length > 0) {
        const min = validVersions.reduce((prev, curr) => (!prev || lt(curr, prev) ? curr : prev))
        const max = validVersions.reduce((prev, curr) => (!prev || gt(curr, prev) ? curr : prev))
        return [min, max]
    }
    return null
}

/**
 * Deeply compares two objects.
 */
export function deepEqual<T>(a: T, b: T, parents: [any, any][] = []): boolean {
    if (typeof a !== 'object' || typeof b !== 'object' || a == null || b == null) {
        return a === b
    }

    // Check for circular references.
    if (parents.some(([aParent, bParent]) => aParent === a && bParent === b)) {
        return true
    }

    const aKeys = Object.keys(a)
    const bKeys = Object.keys(b)
    if (aKeys.length !== bKeys.length) {
        return false
    }

    for (const key of aKeys) {
        if (!bKeys.includes(key)) {
            return false
        }

        if (!deepEqual(a[key], b[key], parents.concat([[a, b]]))) {
            return false
        }
    }

    return true
}

/**
 * Converts the root zone name or empty name to '(root)'.
 */
export function unrootZone(value: string | null | undefined): string {
    if (value == null || value.trim() === '.') {
        return '(root)'
    }
    return value
}

/**
 * Returns message icon matching the severity.
 * @param severity message severity
 */
export function getIconBySeverity(severity: Severity): string {
    switch (severity) {
        case Severity.success:
            return 'pi pi-check'
        case Severity.warn:
            return 'pi pi-exclamation-triangle'
        case Severity.info:
            return 'pi pi-info-circle'
        case Severity.error:
            return 'pi pi-times-circle'
        case Severity.secondary:
            return 'pi pi-info-circle'
    }
}

/**
 * Names of the DHCPv4 relay agent information (option 82) sub-options
 * by their codes, per RFC 3046 and related RFCs.
 */
const relayAgentSubOptionNames: { [code: number]: string } = {
    1: 'circuit-id',
    2: 'remote-id',
    4: 'docsis-device-class',
    5: 'link-selection',
    6: 'subscriber-id',
    7: 'radius-attributes',
    8: 'authentication',
    9: 'vendor-specific',
    10: 'relay-agent-flags',
    11: 'server-id-override',
    12: 'relay-id',
    151: 'virtual-subnet-selection',
    152: 'virtual-subnet-selection-control',
}

/**
 * Decodes the hex-encoded DHCP Relay Agent Info (82) sub-options in the
 * user-context. Modifies the input object in place.
 */
export function decodeUserContextOptions(userContext: Record<string, any> | null | undefined) {
    let suboptions = userContext?.['ISC']?.['relay-agent-info']?.['sub-options']
    if (
        // Must be defined and a string.
        !suboptions ||
        typeof suboptions !== 'string' ||
        // Must be prefixed by 0x and have an even number of hex digits.
        suboptions.length < 2 ||
        suboptions.length % 2 !== 0 ||
        suboptions.slice(0, 2).toLowerCase() !== '0x' ||
        !/^[0-9a-fA-F]+$/.test(suboptions.slice(2))
    ) {
        return
    }

    suboptions = suboptions.slice(2) // Remove the 0x prefix.
    const fields: Record<string, any> = {}
    let pos = 0
    const totalBytes = suboptions.length / 2

    while (pos < totalBytes) {
        // Need at least the code and length bytes.
        if (pos + 2 > totalBytes) {
            break
        }
        const code = parseInt(suboptions.substr(pos * 2, 2), 16)
        const length = parseInt(suboptions.substr((pos + 1) * 2, 2), 16)
        // The declared length must not run past the end of the data.
        if (pos + 2 + length > totalBytes) {
            break
        }
        const name = relayAgentSubOptionNames[code] || `suboption-${code}`
        fields[name] = '0x' + suboptions.substr((pos + 2) * 2, length * 2)

        pos += 2 + length
    }
    userContext['ISC']['relay-agent-info']['sub-options'] = fields
}

/**
 * Convert array of 16 byte values to UUID string format of the form:
 * XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX
 *
 * Adopted from https://github.com/uuidjs/uuid/blob/main/src/stringify.ts .
 * Robert Kieffer <https://github.com/uuidjs/uuid> MIT License
 */
const byteToHex: string[] = []

for (let i = 0; i < 256; ++i) {
    byteToHex.push((i + 0x100).toString(16).slice(1))
}

/**
 * Generates a random UUID (v4).
 *
 * Adopted from https://github.com/uuidjs/uuid/blob/main/src/v4.ts .
 * Robert Kieffer <https://github.com/uuidjs/uuid> MIT License
 */
export function generateUUID(): string {
    if (crypto.randomUUID) {
        // This function is available only in secure context.
        return crypto.randomUUID()
    }

    const randomBytes = new Uint8Array(16)
    crypto.getRandomValues(randomBytes)

    // Per 4.4, set bits for version and `clock_seq_hi_and_reserved`
    randomBytes[6] = (randomBytes[6] & 0x0f) | 0x40
    randomBytes[8] = (randomBytes[8] & 0x3f) | 0x80

    // Note: Be careful editing this code!  It's been tuned for performance
    // and works in ways you may not expect. See https://github.com/uuidjs/uuid/pull/434
    //
    // Note to future-self: No, you can't remove the `toLowerCase()` call.
    // REF: https://github.com/uuidjs/uuid/pull/677#issuecomment-1757351351
    return (
        byteToHex[randomBytes[0]] +
        byteToHex[randomBytes[1]] +
        byteToHex[randomBytes[2]] +
        byteToHex[randomBytes[3]] +
        '-' +
        byteToHex[randomBytes[4]] +
        byteToHex[randomBytes[5]] +
        '-' +
        byteToHex[randomBytes[6]] +
        byteToHex[randomBytes[7]] +
        '-' +
        byteToHex[randomBytes[8]] +
        byteToHex[randomBytes[9]] +
        '-' +
        byteToHex[randomBytes[10]] +
        byteToHex[randomBytes[11]] +
        byteToHex[randomBytes[12]] +
        byteToHex[randomBytes[13]] +
        byteToHex[randomBytes[14]] +
        byteToHex[randomBytes[15]]
    ).toLowerCase()
}

/**
 * Returns label for any authentication method ID supported by Stork.
 * @param authenticationMethodID authentication method ID supported by Stork
 */
export function getAuthenticationMethodLabel(authenticationMethodID: string): string {
    switch (authenticationMethodID) {
        case 'ldap':
        case 'oidc':
            return authenticationMethodID.toUpperCase()
        default:
            return authenticationMethodID
    }
}
