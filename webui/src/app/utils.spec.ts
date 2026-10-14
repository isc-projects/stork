import { TestBed } from '@angular/core/testing'
import {
    clamp,
    stringToHex,
    getErrorMessage,
    humanCount,
    formatShortExcludedPrefix,
    getGrafanaUrl,
    getBaseApiPath,
    datetimeToLocal,
    uncamelCase,
    getSeverityByIndex,
    formatNoun,
    deepCopy,
    daemonNameToFriendlyName,
    unhyphen,
    getVersionRange,
    deepEqual,
    decodeUserContextOptions,
    durationToString,
    generateUUID,
    getAuthenticationMethodLabel,
    epochToLocal,
    leftZeroPadding,
} from './utils'

describe('utils', () => {
    let baseElement: HTMLBaseElement

    beforeEach(() => {
        TestBed.configureTestingModule({})
        baseElement = document.createElement('base')
        baseElement.href = '/'
        document.head.appendChild(baseElement)
    })

    afterEach(() => {
        baseElement.remove()
    })

    it('clamps should return return proper number', () => {
        // Integers - in range
        expect(clamp(1, 0, 2)).toBe(1)
        // Integers - on lower bound
        expect(clamp(0, 0, 2)).toBe(0)
        // Integers - below lower bound
        expect(clamp(-1, 0, 2)).toBe(0)
        // Integers - on upper bound
        expect(clamp(2, 0, 2)).toBe(2)
        // Integers - above upper bound
        expect(clamp(3, 0, 2)).toBe(2)

        // Floats - in range
        expect(clamp(1.5, 0.4, 2.22)).toBe(1.5)
        // Floats - on lower bound
        expect(clamp(0.4, 0.4, 2.22)).toBe(0.4)
        // Floats - below lower bound
        expect(clamp(0.1, 0.4, 2.22)).toBe(0.4)
        // Floats - on upper bound
        expect(clamp(2.22, 0.4, 2.22)).toBe(2.22)
        // Floats - above upper bound
        expect(clamp(3.22, 0.4, 2.22)).toBe(2.22)

        // Floats - value as negative infinity
        expect(clamp(Number.NEGATIVE_INFINITY, 0, 1)).toBe(0)
        // Floats - value as positive infinity
        expect(clamp(Number.POSITIVE_INFINITY, 0, 1)).toBe(1)
        // Floats - bounds as infinities
        expect(clamp(3, Number.NEGATIVE_INFINITY, Number.POSITIVE_INFINITY)).toBe(3)
    })

    it('human count should return proper string for any number', () => {
        // Arrange
        const int = 12345678
        const float = 1234567890
        const bigInt = BigInt('1234567890000000000000000000000000')
        const smallInt = 1
        const str = 'foo'
        const nan = Number.NaN
        const boolean = true as any
        const nullValue = null

        // Act
        const strInt = humanCount(int)
        const strFloat = humanCount(float)
        const strBigInt = humanCount(bigInt)
        const strSmallInt = humanCount(smallInt)
        const strStr = humanCount(str)
        const nanStr = humanCount(nan)
        const boolStr = humanCount(boolean)
        const nullStr = humanCount(nullValue)

        // Assert
        expect(strInt).toBe('12.3M')
        expect(strFloat).toBe('1.2G')
        expect(strBigInt).toBe('1234567890.0Y')
        expect(strSmallInt).toBe('1')
        expect(strStr).toBe('foo')
        expect(nanStr).toBe('NaN')
        expect(boolStr).toBe('true')
        expect(nullStr).toBe('null')
    })

    it('human count should append the base unit if provided', () => {
        expect(humanCount(2, 'B/s')).toBe('2B/s')
        expect(humanCount(2323, 'm')).toBe('2.3km')
    })

    it('human count should round the numbers properly', () => {
        expect(humanCount(999)).toBe('999')
        expect(humanCount(999n)).toBe('999')

        expect(humanCount(1900)).toBe('1.9k')
        expect(humanCount(1900n)).toBe('1.9k')

        expect(humanCount(2000)).toBe('2.0k')
        expect(humanCount(2000n)).toBe('2.0k')

        expect(humanCount(2050)).toBe('2.0k')
        expect(humanCount(2050n)).toBe('2.0k')
        expect(humanCount(2050.000001)).toBe('2.1k')
        expect(humanCount(2051n)).toBe('2.1k')

        expect(humanCount(199_900)).toBe('199.9k')
        expect(humanCount(199_900n)).toBe('199.9k')
        expect(humanCount(199_999)).toBe('200.0k')
        expect(humanCount(199_999n)).toBe('200.0k')

        expect(humanCount(1_222_333_444_555_666_777_888_999_000n)).toBe('1222.3Y')
        expect(humanCount(222_333_444_555_666_777_888_999_000n)).toBe('222.3Y')
        expect(humanCount(22_333_444_555_666_777_888_999_000n)).toBe('22.3Y')
        expect(humanCount(2_333_444_555_666_777_888_999_000n)).toBe('2.3Y')
    })

    it('clamps should return return proper number', () => {
        // Integers - in range
        expect(clamp(1, 0, 2)).toBe(1)
        // Integers - on lower bound
        expect(clamp(0, 0, 2)).toBe(0)
        // Integers - below lower bound
        expect(clamp(-1, 0, 2)).toBe(0)
        // Integers - on upper bound
        expect(clamp(2, 0, 2)).toBe(2)
        // Integers - above upper bound
        expect(clamp(3, 0, 2)).toBe(2)

        // Floats - in range
        expect(clamp(1.5, 0.4, 2.22)).toBe(1.5)
        // Floats - on lower bound
        expect(clamp(0.4, 0.4, 2.22)).toBe(0.4)
        // Floats - below lower bound
        expect(clamp(0.1, 0.4, 2.22)).toBe(0.4)
        // Floats - on upper bound
        expect(clamp(2.22, 0.4, 2.22)).toBe(2.22)
        // Floats - above upper bound
        expect(clamp(3.22, 0.4, 2.22)).toBe(2.22)

        // Floats - value as negative infinity
        expect(clamp(Number.NEGATIVE_INFINITY, 0, 1)).toBe(0)
        // Floats - value as positive infinity
        expect(clamp(Number.POSITIVE_INFINITY, 0, 1)).toBe(1)
        // Floats - bounds as infinities
        expect(clamp(3, Number.NEGATIVE_INFINITY, Number.POSITIVE_INFINITY)).toBe(3)
    })

    it('converts text to a string of hexadecimal digits', () => {
        // Lower case.
        expect(stringToHex('abcdefghi')).toBe('61:62:63:64:65:66:67:68:69')
        // Upper case with non-default separator.
        expect(stringToHex('MY OH MY', '-')).toBe('4d-59-20-4f-48-20-4d-59')
        // Empty string.
        expect(stringToHex('')).toBe('')
    })

    it('should format duration correctly', () => {
        expect(durationToString(null)).toBe(null)
        expect(durationToString(undefined)).toBe(undefined)
        expect(durationToString('7d6h5m4s3ms2µs1ns')).toBe(
            '7 days 6 hours 5 minutes 4 seconds 3 milliseconds 2 microseconds 1 nanosecond'
        )
        expect(durationToString('1h2m3.4567s')).toBe('1 hour 2 minutes 3.5 seconds')
        expect(durationToString('1h2m3.1s')).toBe('1 hour 2 minutes 3.1 seconds')
        expect(durationToString('0s')).toBe('0 seconds')
        expect(durationToString('1m')).toBe('1 minute')
        expect(durationToString('2h3m4s')).toBe('2 hours 3 minutes 4 seconds')
        expect(durationToString('1h2m3.4567s')).toBe('1 hour 2 minutes 3.5 seconds')
        expect(durationToString('3d')).toBe('3 days')
        expect(durationToString('0d')).toBe('0 seconds')
        expect(durationToString('')).toBe('0 seconds')
        expect(durationToString('1w')).toBe('1 w')
        expect(durationToString('42ms')).toBe('42 milliseconds')
        expect(durationToString('42µs')).toBe('42 microseconds')
        expect(durationToString('42ns')).toBe('42 nanoseconds')
    })

    it('should format short duration correctly', () => {
        expect(durationToString(null)).toBe(null)
        expect(durationToString(undefined)).toBe(undefined)
        expect(durationToString('7d6h5m4s3ms2µs1ns', true)).toBe('7d 6h 5m 4s 3ms 2µs 1ns')
        expect(durationToString('1h2m3.4567s', true)).toBe('1h 2m 3.5s')
        expect(durationToString('1h2m3.1s', true)).toBe('1h 2m 3.1s')
        expect(durationToString('0s', true)).toBe('0s')
        expect(durationToString('1m', true)).toBe('1m')
        expect(durationToString('2h3m4s', true)).toBe('2h 3m 4s')
        expect(durationToString('1h2m3.4567s', true)).toBe('1h 2m 3.5s')
        expect(durationToString('3d', true)).toBe('3d')
        expect(durationToString('0d', true)).toBe('0s')
        expect(durationToString('', true)).toBe('0s')
        expect(durationToString('1w', true)).toBe('1w')
        expect(durationToString('42ms', true)).toBe('42ms')
        expect(durationToString('42µs', true)).toBe('42µs')
        expect(durationToString('42ns', true)).toBe('42ns')
    })

    it('should format duration specified as a number correctly', () => {
        expect(durationToString(42)).toBe('42 seconds')
        expect(durationToString(42.1)).toBe('42.1 seconds')
        expect(durationToString(67.123, false, 2)).toBe('1 minute 7.12 seconds')
        expect(durationToString(243.243, false, 0)).toBe('4 minutes 3 seconds')
        expect(durationToString(100)).toBe('1 minute 40 seconds')
        expect(durationToString(3723)).toBe('1 hour 2 minutes 3 seconds')
        expect(durationToString(93784)).toBe('1 day 2 hours 3 minutes 4 seconds')
        expect(durationToString(31536000)).toBe('1 year')
    })

    it('should not crash if the value is invalid', () => {
        expect(durationToString('invalid')).toBe('0 seconds')
        expect(durationToString('0')).toBe('0 seconds')
    })

    it('retrieves the error message properly', () => {
        const testCases: (object | [object, string])[] = [
            // Error wrapper
            {
                error: {
                    message: 'expected message',
                },
                statusText: 'unexpected message',
                status: 500,
                message: 'unexpected message',
                cause: 'unexpected message',
                name: 'unexpected message',
                toString: () => 'unexpected message',
            },
            // HTTP error with status text
            {
                statusText: 'expected message',
                status: 500,
                message: 'unexpected message',
                cause: 'unexpected message',
                name: 'unexpected message',
                toString: () => 'unexpected message',
            },
            // HTTP error without status text
            [
                {
                    status: 500,
                    message: 'unexpected message',
                    cause: 'unexpected message',
                    name: 'unexpected message',
                    toString: () => 'unexpected message',
                },
                'status: 500',
            ],
            // Message container
            {
                message: 'expected message',
                cause: 'unexpected message',
                name: 'unexpected message',
                toString: () => 'unexpected message',
            },
            // Error with a cause
            {
                cause: 'expected message',
                name: 'unexpected message',
                toString: () => 'unexpected message',
            },
            // Error with a name
            {
                name: 'expected message',
                toString: () => 'unexpected message',
            },
            // Any object
            {
                toString: () => 'expected message',
            },
            // An error object
            Error('expected message'),
        ]

        for (const testCase of testCases) {
            let error = testCase
            let expectedMessage = 'expected message'
            if (testCase instanceof Array) {
                error = testCase[0]
                expectedMessage = testCase[1]
            }
            const actualMessage = getErrorMessage(error)
            expect(actualMessage).toBe(expectedMessage, error)
        }
    })

    it('should shorten the excluded prefix if has common part with a prefix', () => {
        const excludedPrefix = 'fe80:42::/96'
        const prefix = 'fe80::/64'
        expect(formatShortExcludedPrefix(prefix, excludedPrefix)).toBe('~:42::/96')
    })

    it('should not shorten if the excluded prefix has no common part with a prefix', () => {
        const excludedPrefix = '3001::/96'
        const prefix = 'fe80::/64'
        expect(formatShortExcludedPrefix(prefix, excludedPrefix)).toBe('3001::/96')
    })

    it('should shorten if the prefix and excluded prefix has common part but one of them is not in a canonical form', () => {
        const excludedPrefix = 'fe80:42::/96'
        const prefix = 'fe80:0000::/64'
        expect(formatShortExcludedPrefix(prefix, excludedPrefix)).toBe('~:42::/96')
    })

    it('should throw if the prefix is not IPv6', () => {
        const prefix = 'foo'
        const excludedPrefix = 'fe80:42::/96'
        expect(() => formatShortExcludedPrefix(prefix, excludedPrefix)).toThrowError(
            'Error: Given IPv6 is not confirm to a valid IPv6 address'
        )
    })

    it('should throw if the excluded prefix is not IPv6', () => {
        const prefix = 'fe80::/64'
        const excludedPrefix = 'foo'
        expect(() => formatShortExcludedPrefix(prefix, excludedPrefix)).toThrowError(
            'Error: Given IPv6 is not confirm to a valid IPv6 address'
        )
    })

    it('should produce a valid link Grafana URL even if the base URL contains a segment', () => {
        const baseURL = 'http://grafana.url/segment'
        let grafanaURL = getGrafanaUrl(baseURL, 'hRf18FvWz')
        expect(grafanaURL).toBe('http://grafana.url/segment/d/hRf18FvWz/')
        grafanaURL = getGrafanaUrl(baseURL, 'AQPHKJUGz')
        expect(grafanaURL).toBe('http://grafana.url/segment/d/AQPHKJUGz/')
        grafanaURL = getGrafanaUrl(baseURL, 'netconf')
        expect(grafanaURL).toBe('http://grafana.url/segment/d/netconf/')
        grafanaURL = getGrafanaUrl(baseURL, '')
        expect(grafanaURL).toBe('')
        grafanaURL = getGrafanaUrl('', 'foobar')
        expect(grafanaURL).toBe('')
        grafanaURL = getGrafanaUrl('', '')
        expect(grafanaURL).toBe('')
    })

    it('should parse string to datetime', () => {
        const date = '1353-10-31T12:34:56Z'
        expect(datetimeToLocal(date)).toMatch(/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}$/)
    })

    it('should parse string to datetime with milliseconds', () => {
        const date = '1353-10-31T12:34:56.123Z'
        expect(datetimeToLocal(date, true)).toMatch(/^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3}$/)
    })

    it('should not parse null to datetime', () => {
        expect(datetimeToLocal(null)).toBeNull()
    })

    it('datetimeToLocal should format datetime in the local time zone', () => {
        // The date is constructed from the local date and time parts, so the
        // formatted value is the same in any time zone.
        const date = new Date(2024, 0, 2, 3, 4, 5, 6)
        expect(datetimeToLocal(date)).toBe('2024-01-02 03:04:05')
        expect(datetimeToLocal(date, true)).toBe('2024-01-02 03:04:05.006')
        expect(datetimeToLocal(date.getTime(), true)).toBe('2024-01-02 03:04:05.006')
    })

    it('datetimeToLocal should return value as string if it cannot be parsed to datetime', () => {
        expect(datetimeToLocal('foo')).toBe('foo')
        expect(datetimeToLocal('')).toBe('')
    })

    it('should pad the number with zeros', () => {
        expect(leftZeroPadding(1)).toBe('01')
        expect(leftZeroPadding(9)).toBe('09')
        expect(leftZeroPadding(19)).toBe('19')
        expect(leftZeroPadding(19, 3)).toBe('019')
        expect(leftZeroPadding(19, 6)).toBe('000019')
    })

    it('should convert epoch time to local time', () => {
        expect(epochToLocal(1716796800, false)).toBe(datetimeToLocal(new Date(1716796800000)))
    })

    it('should convert epoch time to local time with fractional part', () => {
        expect(epochToLocal(1716796800.123, false)).toBe(datetimeToLocal(new Date(1716796800123)))
    })

    it('should convert epoch time to local time with milliseconds', () => {
        expect(epochToLocal(1716796800, true)).toBe(datetimeToLocal(new Date(1716796800000), true))
    })

    it('should not change the non-relative API path', () => {
        const baseElement = document.querySelector('head base') as HTMLBaseElement
        expect(baseElement).not.toBeNull()
        const baseApiPath = getBaseApiPath('http://api')
        expect(baseApiPath).toBe('http://api')
    })

    it('should not change the API path if the base tag is missing', () => {
        const baseElement = document.querySelector('head base') as HTMLBaseElement
        expect(baseElement).not.toBeNull()
        baseElement.remove()
        const baseApiPath = getBaseApiPath('/api')
        expect(baseApiPath).toBe('/api')
    })

    it('should concat the base URL with the API path if base URL is known', () => {
        const baseElement = document.querySelector('head base') as HTMLBaseElement
        expect(baseElement).not.toBeNull()
        baseElement.href = '/foo/'
        const baseApiPath = getBaseApiPath('/bar')
        expect(baseApiPath).toContain('/foo/bar')
    })

    it('should convert a camel case name to a user-friendly parameter name', () => {
        expect(uncamelCase('ddnsParameterName')).toBe('DDNS Parameter Name')
        expect(uncamelCase('dhcpDdnsValue')).toBe('DHCP DDNS Value')
        expect(uncamelCase('dhcpValue')).toBe('DHCP Value')
        expect(uncamelCase('pdValue')).toBe('PD Value')
        expect(uncamelCase('ipPrefix')).toBe('IP Prefix')
        expect(uncamelCase('naValue')).toBe('NA Value')
        expect(uncamelCase('na')).toBe('NA')
        expect(uncamelCase('ip')).toBe('IP')
        expect(uncamelCase('pd')).toBe('PD')
        expect(uncamelCase('innerPdValue')).toBe('Inner PD Value')
        expect(uncamelCase('innerPds')).toBe('Inner PDs')
        expect(uncamelCase('innerIpPrefix')).toBe('Inner IP Prefix')
        expect(uncamelCase('innerIps')).toBe('Inner IPs')
        expect(uncamelCase('innerNaValue')).toBe('Inner NA Value')
        expect(uncamelCase('innerNas')).toBe('Inner NAs')
        expect(uncamelCase('innerNascar')).toBe('Inner Nascar')
        expect(uncamelCase('idValue')).toBe('ID Value')
        expect(uncamelCase('innerIdValue')).toBe('Inner ID Value')
        expect(uncamelCase('innerIds')).toBe('Inner IDs')
        expect(uncamelCase('anotherParameter')).toBe('Another Parameter')
        expect(uncamelCase('_withUnderscore')).toBe('With Underscore')
        expect(uncamelCase('  ')).toBe('  ')
    })

    it('should convert a name with hyphens to camel case', () => {
        expect(unhyphen('ddns-parameter-name')).toBe('ddnsParameterName')
        expect(unhyphen('pd-value')).toBe('pdValue')
        expect(unhyphen('ip-prefix')).toBe('ipPrefix')
        expect(unhyphen('double--hyphen')).toBe('doubleHyphen')
        expect(unhyphen('camelCaseAlready')).toBe('camelCaseAlready')
        expect(unhyphen('  ')).toBe('  ')
    })

    it('should return severity by index', () => {
        expect(getSeverityByIndex(0)).toBe('success')
        expect(getSeverityByIndex(1)).toBe('warn')
        expect(getSeverityByIndex(2)).toBe('danger')
        expect(getSeverityByIndex(3)).toBe('info')
        expect(getSeverityByIndex(4)).toBe('info')
    })

    it('should format a singular noun', () => {
        expect(formatNoun(1, 'dog', 's')).toBe('1 dog')
        expect(formatNoun(-1, 'dog', 's')).toBe('-1 dog')
    })

    it('should format a plural noun', () => {
        expect(formatNoun(0, 'access', 'es')).toBe('0 accesses')
        expect(formatNoun(-2, 'access', 'es')).toBe('-2 accesses')
        expect(formatNoun(6, 'access', 'es')).toBe('6 accesses')
    })

    it('should deep copy structure', () => {
        interface ThreeType {
            four: boolean
        }
        interface FiveType {
            six: number
        }
        interface CopiedType {
            one: string
            two: number
            three: ThreeType
            five: FiveType[]
        }
        // Create a structure to be copied.
        const original: CopiedType = {
            one: 'one',
            two: 2,
            three: {
                four: true,
            },
            five: [
                {
                    six: 6,
                },
            ],
        }
        // Copy the structure.
        const copy: CopiedType = deepCopy(original)
        expect(copy.one).toBe('one')
        expect(copy.two).toBe(2)
        expect(copy.three.four).toBeTrue()
        expect(copy.five.length).toBe(1)
        expect(copy.five[0].six).toBe(6)

        // Modifying the contents of the copied structure should not
        // affect the original.
        copy.one = 'foo'
        copy.two = 10
        copy.three.four = false
        copy.five[0].six = 123

        expect(original.one).toBe('one')
        expect(original.two).toBe(2)
        expect(original.three.four).toBeTrue()
        expect(original.five.length).toBe(1)
        expect(original.five[0].six).toBe(6)
    })

    it('should return friendly daemon name', () => {
        expect(daemonNameToFriendlyName('ca')).toBe('CA')
        expect(daemonNameToFriendlyName('d2')).toBe('DDNS')
        expect(daemonNameToFriendlyName('dhcp4')).toBe('DHCPv4')
        expect(daemonNameToFriendlyName('dhcp6')).toBe('DHCPv6')
        expect(daemonNameToFriendlyName('netconf')).toBe('NETCONF')
        expect(daemonNameToFriendlyName('named')).toBe('named')
        expect(daemonNameToFriendlyName('pdns')).toBe('pdns_server')
        expect(daemonNameToFriendlyName('unsupported')).toBe('Unsupported')
        expect(daemonNameToFriendlyName('')).toBe('')
        expect(daemonNameToFriendlyName(null)).toBeNull()
        expect(daemonNameToFriendlyName(undefined)).toBeUndefined()
    })

    it('should return valid version range', () => {
        expect(getVersionRange(['1.2.3', '0.0.1', '2.4.1', '1.1.1'])).toEqual(['0.0.1', '2.4.1'])
        expect(getVersionRange(['1.1.1', '1.1.1'])).toEqual(['1.1.1', '1.1.1'])
        expect(getVersionRange(['2.3.2'])).toEqual(['2.3.2', '2.3.2'])
        expect(getVersionRange(['2.3.2', null, '3.3.0'])).toEqual(['2.3.2', '3.3.0'])
        expect(getVersionRange(['10', '3.3.0'])).toEqual(['3.3.0', '3.3.0'])
        expect(getVersionRange([])).toBeFalsy()
    })

    it('should compare the primitive values', () => {
        expect(deepEqual(1, 1)).toBeTrue()
        expect(deepEqual(1, 2)).toBeFalse()

        expect(deepEqual('foo', 'foo')).toBeTrue()
        expect(deepEqual('foo', 'bar')).toBeFalse()

        expect(deepEqual(true, true)).toBeTrue()
        expect(deepEqual(true, false)).toBeFalse()

        expect(deepEqual(null, null)).toBeTrue()
        expect(deepEqual(null, undefined)).toBeFalse()
        expect(deepEqual(undefined, undefined)).toBeTrue()
        expect(deepEqual(null, {})).toBeFalse()
    })

    it('should compare the arrays', () => {
        expect(deepEqual([1, 2, 3], [1, 2, 3])).toBeTrue()
        expect(deepEqual([1, 2, 3], [1, 2, 4])).toBeFalse()

        expect(deepEqual(['foo', 'bar'], ['foo', 'bar'])).toBeTrue()
        expect(deepEqual(['foo', 'bar'], ['foo', 'baz'])).toBeFalse()
        expect(deepEqual(['foo', 'bar'], ['foo'])).toBeFalse()
        expect(deepEqual(['foo', 'bar'], ['foo', 'bar', 'baz'])).toBeFalse()
        expect(deepEqual(['foo', 'bar'], ['bar', 'foo'])).toBeFalse()

        expect(deepEqual([true, false], [true, false])).toBeTrue()
        expect(deepEqual([true, false], [false, true])).toBeFalse()
        expect(deepEqual([true, false], [1, 0])).toBeFalse()
    })

    it('should compare the objects', () => {
        expect(deepEqual({ foo: 'bar' }, { foo: 'bar' })).toBeTrue()
        expect(deepEqual({ foo: 'bar' }, { foo: 'baz' })).toBeFalse()
        expect(deepEqual({ foo: 'bar' }, { bar: 'foo' })).toBeFalse()
        expect(deepEqual({ foo: 'bar' }, { foo: 'bar', bar: 'foo' })).toBeFalse()
    })

    it('should compare the nested objects', () => {
        expect(deepEqual({ foo: { bar: 'baz' } }, { foo: { bar: 'baz' } })).toBeTrue()
        expect(deepEqual({ foo: { bar: 'baz' } }, { foo: { bar: 'foo' } })).toBeFalse()
        expect(deepEqual({ foo: { bar: 'baz' } }, { foo: { baz: 'bar' } })).toBeFalse()
        expect(deepEqual({ foo: { bar: 'baz' } }, { foo: { bar: 'baz', baz: 'bar' } })).toBeFalse()

        expect(deepEqual([{ foo: 'bar' }, { bar: 'baz' }, 42], [{ foo: 'bar' }, { bar: 'baz' }, 42])).toBeTrue()
        expect(deepEqual([{ foo: 'bar' }, { bar: 'baz' }, 42], [{ foo: 'bar' }, { bar: 'boz' }, 42])).toBeFalse()
    })

    it('should compare the objects with circular references', () => {
        const a: any = {}
        a.b = a
        const c: any = {}
        c.d = c
        expect(deepEqual(a, a)).toBeTrue()
        expect(deepEqual(a, c)).toBeFalse()
    })

    it('should decode relay agent sub-options in the user context', () => {
        const userContext = {
            ISC: {
                'relay-agent-info': {
                    'sub-options':
                        // Line 1+2: Indices for the hex string below, for easier reading.
                        // Line 3: Indices of the sub-options.
                        // 0                   10                  20                  30                  40                  50                  60
                        // 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7
                        // 0                                                                     2                             3
                        '0x0121416e646572736f6e5f434f5f45372d32303a312f372f312f32383030322f47313a020d000000000000009444244423a06110130303236202d2000000000512201f44',
                },
            },
        }
        decodeUserContextOptions(userContext)
        const suboptions = userContext['ISC']['relay-agent-info']['sub-options']
        expect(typeof suboptions).toBe('object')
        const suboptionsObject = suboptions as unknown as Record<string, any>
        expect(suboptionsObject).toEqual({
            'circuit-id': '0x416e646572736f6e5f434f5f45372d32303a312f372f312f32383030322f47313a',
            'remote-id': '0x000000000000009444244423a0',
            'suboption-97': '0x130303236202d2000000000512201f44',
        })
    })

    it('should not decode relay agent sub-options if the user context is invalid', () => {
        // Null user context.
        let userContext = null
        decodeUserContextOptions(userContext)
        expect(userContext).toBeNull()

        // Empty user context.
        userContext = {}
        decodeUserContextOptions(userContext)
        expect(userContext).toEqual({})

        // Non-hex sub-options.
        userContext = { ISC: { 'relay-agent-info': { 'sub-options': 'invalid' } } }
        decodeUserContextOptions(userContext)
        expect(userContext['ISC']['relay-agent-info']['sub-options']).toBe('invalid')

        // Missing 0x prefix in sub-options.
        userContext = { ISC: { 'relay-agent-info': { 'sub-options': '00000000' } } }
        decodeUserContextOptions(userContext)
        expect(userContext['ISC']['relay-agent-info']['sub-options']).toBe('00000000')

        // Odd number of characters in sub-options.
        userContext = { ISC: { 'relay-agent-info': { 'sub-options': '0x0' } } }
        decodeUserContextOptions(userContext)
        expect(userContext['ISC']['relay-agent-info']['sub-options']).toBe('0x0')

        // Invalid length of the second sub-options.
        userContext = { ISC: { 'relay-agent-info': { 'sub-options': '0x010101FFFFFF' } } }
        decodeUserContextOptions(userContext)
        expect(userContext['ISC']['relay-agent-info']['sub-options']).toEqual({ 'circuit-id': '0x01' })
    })

    it('should return authentication method label', () => {
        expect(getAuthenticationMethodLabel('oidc')).toEqual('OIDC')
        expect(getAuthenticationMethodLabel('ldap')).toEqual('LDAP')
        expect(getAuthenticationMethodLabel('internal')).toEqual('internal')
        expect(getAuthenticationMethodLabel('cuStom')).toEqual('cuStom')
    })

    it('should generate unique UUIDs in secure context', () => {
        const uuid1 = generateUUID()
        const uuid2 = generateUUID()
        expect(uuid1).not.toBe(uuid2)
        expect(uuid1).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/)
        expect(uuid2).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/)
    })

    it('should generate unique UUIDs in insecure context', () => {
        const backup = crypto.randomUUID
        crypto.randomUUID = undefined
        try {
            const uuid1 = generateUUID()
            const uuid2 = generateUUID()
            expect(uuid1).not.toBe(uuid2)
            expect(uuid1).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/)
            expect(uuid2).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/)
        } finally {
            crypto.randomUUID = backup
        }
    })
})
