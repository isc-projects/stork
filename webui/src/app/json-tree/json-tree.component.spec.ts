import { Component, ViewChild } from '@angular/core'
import { ComponentFixture, TestBed, waitForAsync } from '@angular/core/testing'
import { By } from '@angular/platform-browser'

import { JsonTreeComponent } from './json-tree.component'
import { IdentifierComponent } from '../identifier/identifier.component'

describe('JsonTreeComponent', () => {
    let component: JsonTreeComponent
    let fixture: ComponentFixture<JsonTreeComponent>

    beforeEach(waitForAsync(() => {
        TestBed.configureTestingModule({}).compileComponents()
    }))

    beforeEach(() => {
        fixture = TestBed.createComponent(JsonTreeComponent)
        component = fixture.componentInstance
        fixture.detectChanges()
    })

    it('should create', () => {
        expect(component).toBeTruthy()
    })

    it('should display spinner when object is not set', async () => {
        expect(component.hasAssignedValue()).toBeFalse()

        await fixture.whenStable()

        const spinner = fixture.debugElement.query(By.css('.tree-level__value .fa-spinner'))
        expect(spinner).not.toBeNull()
    })

    it('should primitive value be leaf', () => {
        fixture.componentRef.setInput('value', 5)
        fixture.detectChanges()
        const root = fixture.debugElement.query(By.css('.tree-level'))
        expect(root.classes['tree-level--leaf']).toBeTrue()
    })

    it('should empty object be leaf', () => {
        fixture.componentRef.setInput('value', {})
        fixture.detectChanges()
        const root = fixture.debugElement.query(By.css('.tree-level'))
        expect(root.classes['tree-level--leaf']).toBeTrue()
    })

    it('should empty list be leaf', () => {
        fixture.componentRef.setInput('value', [])
        fixture.detectChanges()
        const root = fixture.debugElement.query(By.css('.tree-level'))
        expect(root.classes['tree-level--leaf']).toBeTrue()
    })

    it('should top level omit key', () => {
        fixture.componentRef.setInput('value', 42)
        fixture.detectChanges()
        const root = fixture.debugElement.query(By.css('.tree-level'))
        const key = root.query(By.css('.tree-level__key'))
        expect(key).toBeNull()
    })

    it('should display string key', () => {
        fixture.componentRef.setInput('value', 42)
        fixture.componentRef.setInput('key', 'foo')
        fixture.detectChanges()
        const root = fixture.debugElement.query(By.css('.tree-level'))
        const key = root.query(By.css('.tree-level__key'))
        const keyElement = key.nativeElement as HTMLElement
        expect(key).not.toBeNull()
        expect(keyElement.textContent).toBe('foo')
        // CSS style adds a colon after key, but as pseudo-element
    })

    it('should display numeric key', () => {
        fixture.componentRef.setInput('value', 'foo')
        fixture.componentRef.setInput('key', '42')
        fixture.detectChanges()
        const root = fixture.debugElement.query(By.css('.tree-level'))
        const key = root.query(By.css('.tree-level__key'))
        const keyElement = key.nativeElement as HTMLElement
        expect(key).not.toBeNull()
        expect(keyElement.textContent).toBe('42')
    })

    it('should display special character key', () => {
        const rawKey = '!@#$%^&*()_+-=[];\',./\\{}|:"<>?`~'
        fixture.componentRef.setInput('value', 'foo')
        fixture.componentRef.setInput('key', rawKey)
        fixture.detectChanges()
        const root = fixture.debugElement.query(By.css('.tree-level'))
        const key = root.query(By.css('.tree-level__key'))
        const keyElement = key.nativeElement as HTMLElement
        expect(key).not.toBeNull()
        expect(keyElement.textContent).toBe(rawKey)
    })

    it('should expand single child node', () => {
        fixture.componentRef.setInput('value', [{ foo: 42 }])
        fixture.componentRef.setInput('key', 'baz')
        fixture.componentRef.setInput('autoExpandMaxNodeCount', 0)
        fixture.detectChanges()

        const root = fixture.debugElement.query(By.css('.tree-level'))
        const rootElement = root.nativeElement as HTMLDetailsElement
        expect(rootElement.open).toBeFalse()

        const nested = root.query(By.css('.tree-level'))
        const nestedElement = nested.nativeElement as HTMLDetailsElement
        expect(nestedElement.open).toBeTrue()
    })

    it('should expand children nodes when children count not exceed limit', () => {
        fixture.componentRef.setInput('value', ['foo', 'bar', 'foobar'])
        fixture.componentRef.setInput('key', 'baz')
        fixture.componentRef.setInput('autoExpandMaxNodeCount', 5)
        fixture.componentRef.setInput('forceOpenThisLevel', false)
        fixture.detectChanges()

        const root = fixture.debugElement.query(By.css('.tree-level'))
        const rootElement = root.nativeElement as HTMLDetailsElement
        expect(rootElement.open).toBeTrue()
    })

    it('should not expand children nodes when children count exceed limit', () => {
        fixture.componentRef.setInput('value', ['foo', 'bar', 'foobar'])
        fixture.componentRef.setInput('key', 'baz')
        fixture.componentRef.setInput('autoExpandMaxNodeCount', 2)
        fixture.componentRef.setInput('forceOpenThisLevel', false)
        fixture.detectChanges()

        const root = fixture.debugElement.query(By.css('.tree-level'))
        const rootElement = root.nativeElement as HTMLDetailsElement
        expect(rootElement.open).toBeFalse()
    })

    it('should expand this level node property working', () => {
        fixture.componentRef.setInput('value', ['foo', 'bar', 'foobar'])
        fixture.componentRef.setInput('key', 'baz')
        fixture.componentRef.setInput('autoExpandMaxNodeCount', 0)
        fixture.componentRef.setInput('forceOpenThisLevel', true)
        fixture.detectChanges()

        const root = fixture.debugElement.query(By.css('.tree-level'))
        const rootElement = root.nativeElement as HTMLDetailsElement
        expect(rootElement.open).toBeTrue()
    })

    it('should increase recursion level when nesting', () => {
        fixture.componentRef.setInput('value', {
            'level-1': {
                'level-2': {
                    'level-3': 42,
                },
            },
        })
        fixture.componentRef.setInput('key', 'baz')
        fixture.detectChanges()

        let level = fixture.debugElement.query(By.css('.tree-level'))

        for (let index = 1; index <= 3; index++) {
            level = level.query(By.css('.tree-level'))
            const instance = level.componentInstance as JsonTreeComponent
            expect(instance.recursionLevel()).toBe(index)
        }
    })

    it('should stop render nodes when recursion level exceed', async () => {
        // Generate object
        const recursionLimit = 50

        const content = {}
        let contentLevel = content
        for (let index = 1; index < 2 * recursionLimit; index++) {
            const key = `level-${index}`
            contentLevel[key] = {}
            contentLevel = contentLevel[key]
        }

        // Leaf is not primitive
        contentLevel['foo'] = 42

        fixture.componentRef.setInput('key', 'baz')
        fixture.componentRef.setInput('value', content)
        fixture.detectChanges()
        let instance: JsonTreeComponent = null

        // Iterate over nested nodes
        let level = fixture.debugElement.query(By.css('.tree-level'))
        for (let index = 1; index < recursionLimit; index++) {
            level = level.query(By.css('.tree-level'))
            instance = level.componentInstance as JsonTreeComponent
            expect(instance.recursionLevel()).toBe(index)
        }

        // Reach limit - last node
        level = level.query(By.css('.tree-level'))
        instance = level.componentInstance as JsonTreeComponent
        expect(level).not.toBeNull()
        expect((level.nativeElement as HTMLElement).tagName).toBe('DIV')
        expect(instance.isRecursionLevelReached()).toBeTrue()

        // Check if value mark as load more link
        const value = level.query(By.css('.tree-level__value--clickable'))
        expect(value).not.toBeNull()
        expect((value.nativeElement as HTMLElement).textContent).toContain('Load more')

        // Next node level doesn't exist
        expect(level.query(By.css('.tree-level'))).toBeNull()

        // Clickable link
        const clickableSpan = value.query(By.css('span'))
        const clickableSpanElement = clickableSpan.nativeElement as HTMLElement
        expect(clickableSpan).not.toBeNull()
        expect(clickableSpanElement.tagName).toBe('SPAN')

        // Trig load handler
        const resetHandlerSpy = spyOn(instance, 'onClickResetRecursionLevel').and.callThrough()
        clickableSpanElement.click()
        await fixture.whenStable()
        await expect(resetHandlerSpy).toHaveBeenCalled()

        // Check if next nodes loaded
        fixture.detectChanges()
        await fixture.whenRenderingDone()
        expect(instance.recursionLevel()).toBe(0)

        const levels = fixture.debugElement.queryAll(By.css('.tree-level'))
        expect(levels.length).toBe(2 * recursionLimit + 1)
    })

    it('should reset recursion level after click', () => {
        fixture.componentRef.setInput('recursionLevel', 10)
        expect(component.recursionLevel()).toBe(10)
        component.onClickResetRecursionLevel()
        expect(component.recursionLevel()).toBe(0)
    })

    it('should not display pagination when children count is low', () => {
        const items = [1]
        fixture.componentRef.setInput('value', items)
        expect(component.hasPaginateChildren()).toBeFalse()

        fixture.detectChanges()
        const paginator = fixture.debugElement.query(By.css('.p-paginator'))
        expect(paginator).toBeNull()
    })

    it('should display pagination when children count is high', () => {
        const items = new Array(component.childStep * 3).fill(0)
        fixture.componentRef.setInput('value', items)
        expect(component.hasPaginateChildren()).toBeTrue()

        fixture.detectChanges()
        const paginator = fixture.debugElement.query(By.css('.p-paginator'))
        expect(paginator).not.toBeNull()
    })

    it('should start pagination from first child', () => {
        const items = new Array(42).fill(0)
        fixture.componentRef.setInput('value', items)
        expect(component.childStart()).toBe(0)
    })

    it('should pagination page contains correct number of children', () => {
        const count = 424
        const items = new Array(count).fill(0)
        fixture.componentRef.setInput('value', items)
        expect(component.totalChildrenCount()).toBe(count)
    })

    it('should change page after click on number of page', async () => {
        const count = 424
        const items = new Array(count).fill(0)
        fixture.componentRef.setInput('value', items)

        fixture.detectChanges()
        const paginator = fixture.debugElement.query(By.css('.p-paginator'))
        const pages = paginator.queryAll(By.css('.p-paginator-page'))
        expect(pages.length).toBeGreaterThan(1)
        const page = pages[pages.length - 1]
        const pageElement = page.nativeElement as HTMLElement

        const pageChangedHandler = spyOn(component, 'onPageChildrenChanged').and.callThrough()
        pageElement.click()
        await fixture.whenStable()
        expect(pageChangedHandler).toHaveBeenCalled()
    })

    it('should change page after input number of page and press Enter', async () => {
        const count = 424
        const items = new Array(count).fill(0)
        fixture.componentRef.setInput('value', items)

        fixture.detectChanges()

        const pressEnterHandler = spyOn(component, 'onEnterJumpToPage').and.callThrough()
        const jumpInput = fixture.debugElement.query(By.css('.p-paginator__jump-to-page'))
        const jumpInputElement = jumpInput.nativeElement as HTMLInputElement
        expect(jumpInputElement.tagName).toBe('INPUT')
        // Human input - index starts from 1
        jumpInputElement.value = '2'
        jumpInputElement.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }))
        jumpInputElement.dispatchEvent(new KeyboardEvent('keyup', { key: 'Enter' }))
        await fixture.whenStable()
        expect(pressEnterHandler).toHaveBeenCalled()
    })

    it('should correctly display last page of pagination', async () => {
        const step = component.childStep
        const count = step * 2 + Math.floor(step / 2)
        const items = new Array(count).fill(0)
        fixture.componentRef.setInput('value', items)
        component.onEnterJumpToPage(2)
        fixture.detectChanges()
        await fixture.whenRenderingDone()

        expect(component.childStep).toBe(step)
        expect(component.childStart()).toBe(step * 2)
        expect(component.childEnd()).toBe(count)
    })

    it('should order object (dictionary) by key', () => {
        fixture.componentRef.setInput('value', { c: 3, b: 2, a: 1 })
        fixture.componentRef.setInput('key', null)
        fixture.detectChanges()
        // I hope that it keeps order
        const keys = fixture.debugElement.queryAll(By.css('.tree-level__key'))
        expect(keys.length).toBe(3)
        const rawKeys = keys.map((k) => (k.nativeElement as HTMLElement).textContent)
        expect(rawKeys[0]).toBe('a')
        expect(rawKeys[1]).toBe('b')
        expect(rawKeys[2]).toBe('c')
    })

    it('should order array by index', () => {
        const count = 50
        fixture.componentRef.setInput('value', new Array(count).fill(0))
        fixture.componentRef.setInput('key', null)
        fixture.detectChanges()
        // I hope that it keeps order
        const keys = fixture.debugElement.queryAll(By.css('.tree-level__key'))
        expect(keys.length).toBe(count)
        const rawKeys = keys.map((k) => (k.nativeElement as HTMLElement).textContent)

        for (let index = 0; index < count; index++) {
            expect(rawKeys[index]).toBe(index + '')
        }
    })

    it('should count children', () => {
        const items = new Array(2137).fill(0)
        fixture.componentRef.setInput('value', items)
        expect(component.totalChildrenCount()).toBe(2137)
        fixture.componentRef.setInput('value', { foo: 1, bar: 2, baz: 3 })
        expect(component.totalChildrenCount()).toBe(3)
        fixture.componentRef.setInput('value', [])
        expect(component.totalChildrenCount()).toBe(0)
        fixture.componentRef.setInput('value', 42)
        expect(component.totalChildrenCount()).toBe(0)
    })

    it('should indicate loading when page is changed', async () => {
        const items = new Array(100).fill(0)
        fixture.componentRef.setInput('value', items)
        fixture.detectChanges()

        await fixture.whenRenderingDone()
        expect(component.areChildrenLoading()).toBeFalse()

        const spyRenderHandler = spyOn(component, 'onFinishRenderChildren').and.callThrough()

        component.onEnterJumpToPage(1)
        expect(component.areChildrenLoading()).toBeTrue()
        fixture.detectChanges()

        await fixture.whenRenderingDone()
        // First time - when loading indicator starts
        // Second time - when new items are rendered
        expect(spyRenderHandler).toHaveBeenCalledTimes(2)
        expect(component.areChildrenLoading()).toBe(false)
    })

    it('should recognize primitive types', () => {
        const primitiveTypes = [
            1, // Number
            0.5, // Number float
            true, // boolean
            null, // Nullable
            new Date(), // Date
        ]

        for (const item of primitiveTypes) {
            fixture.componentRef.setInput('value', item)
            expect(component.isPrimitive()).toBeTrue()

            fixture.detectChanges()
            const root = fixture.debugElement.query(By.css('.tree-level--leaf'))
            expect(root).not.toBeNull()
        }
    })

    it('should recognize complex types', () => {
        class Foo {}

        const complexTypes = [
            {}, // Standard
            { a: 1 }, // Standard with value
            new Foo(), // Instance of class
            Object.create({}), // Object without prototype
            Object.create(null), // Empty, raw, virgin object
            [], // Array
            [1, 2], // Array wth values
            // function () {}, // Old-style function is forbidden by CI
            () => {}, // Arrow function
        ]

        // Isn't top level
        fixture.componentRef.setInput('key', 'foo')

        for (const item of complexTypes) {
            fixture.componentRef.setInput('value', item)
            expect(component.isComplex()).toBeTrue()
            expect(component.isPrimitive()).toBeFalse()
        }
    })

    it('should recognize array types', () => {
        // Completely not recommended
        class Foo extends Array {}

        const arrayTypes = [
            [], // Empty array
            [1, 2, 3], // Array with values
            new Foo(), // Custom subclass
        ]

        // Isn't root level
        fixture.componentRef.setInput('key', 'foo')

        for (const item of arrayTypes) {
            fixture.componentRef.setInput('value', item)
            expect(component.isArray()).toBeTrue()

            fixture.detectChanges()
            const element = fixture.debugElement.query(By.css('.tree-level__value--array'))
            expect(element).not.toBeNull()
        }
    })

    it('should recognize strings', () => {
        const strings = [
            '', // Empty
            'foobar', // Standard
            ' ', // Whitespace
            '\r', // Caret
        ]

        for (const item of strings) {
            fixture.componentRef.setInput('value', item)
            expect(component.isString()).toBeTrue()

            fixture.detectChanges()
            const element = fixture.debugElement.query(By.css('.tree-level__value--string'))
            expect(element).not.toBeNull()
        }
    })

    it('should recognize numbers', () => {
        const numbers = [
            0, // Zero
            42, // Integer
            -1, // Negative
            3.14, // Float
            10 ** 100, // Big integer
            parseFloat('Infinity'), // Infinity
            parseFloat('NaN'), // Not a number, but still number
        ]

        for (const item of numbers) {
            fixture.componentRef.setInput('value', item)
            expect(component.isNumber()).toBeTrue()
        }
    })

    it('should recognize empty objects', () => {
        class Foo {}

        const empties = [
            [{}, 'object'], // Object
            [[], 'array'], // Array
            [new Foo(), 'object'], // Empty instance
        ]

        for (const [item, kind] of empties) {
            fixture.componentRef.setInput('value', item)
            expect(component.isEmpty()).toBeTrue()

            fixture.detectChanges()
            const root = fixture.debugElement.query(By.css('.tree-level--leaf'))
            expect(root).not.toBeNull()
            const classSelector = kind === 'object' ? '.tree-level__value--object' : '.tree-level__value--array'
            const value = root.query(By.css(classSelector))
            expect(value).not.toBeNull()
        }
    })

    it('should distinguish plain object from array', () => {
        fixture.componentRef.setInput('value', {})
        expect(component.isObject()).toBeTrue()

        fixture.componentRef.setInput('value', [])
        expect(component.isObject()).toBeFalse()
    })

    it('should recognize null or undefined', () => {
        fixture.componentRef.setInput('value', null)
        expect(component.isNullOrUndefined()).toBeTrue()

        fixture.componentRef.setInput('value', undefined)
        expect(component.isNullOrUndefined()).toBeTrue()
    })

    it('should indicate top level', () => {
        const emptyKeys = ['', null, undefined]

        for (const key of emptyKeys) {
            fixture.componentRef.setInput('key', key)
            expect(component.isRootLevel()).toBeTrue()
        }
    })

    it('should indicate when value is not set', () => {
        // Root level, empty value
        fixture.componentRef.setInput('key', null)
        fixture.componentRef.setInput('value', null)
        expect(component.hasAssignedValue()).toBeFalse()

        fixture.componentRef.setInput('key', null)
        fixture.componentRef.setInput('value', undefined)
        expect(component.hasAssignedValue()).toBeFalse()

        // Root level, set value
        fixture.componentRef.setInput('key', null)
        fixture.componentRef.setInput('value', 42)
        expect(component.hasAssignedValue()).toBeTrue()

        // Nested level, empty value
        fixture.componentRef.setInput('key', 'foo')
        fixture.componentRef.setInput('value', null)
        expect(component.hasAssignedValue()).toBeTrue()

        // Nested level, set value
        fixture.componentRef.setInput('key', 'foo')
        fixture.componentRef.setInput('value', 42)
        expect(component.hasAssignedValue()).toBeTrue()
    })

    it('should recognize when object is corrupted', () => {
        const corruptedValues = [
            '[1,2,3', // Skipped square bracket
            '1,2,3}', // Skipped curly bracket
            ['', 1, true], // Mishmash array
        ]

        for (const item of corruptedValues) {
            fixture.componentRef.setInput('value', item)
            expect(component.isCorrupted()).toBeTrue()
        }
    })

    it('should recognize that has only one child', () => {
        fixture.componentRef.setInput('value', { foo: 'bar' })
        expect(component.hasSingleChild()).toBeTrue()

        fixture.componentRef.setInput('value', ['baz'])
        expect(component.hasSingleChild()).toBeTrue()

        fixture.componentRef.setInput('value', { foo: 'bar', baz: 42 })
        expect(component.hasSingleChild()).toBeFalse()

        fixture.componentRef.setInput('value', {})
        expect(component.hasSingleChild()).toBeFalse()

        fixture.componentRef.setInput('value', [])
        expect(component.hasSingleChild()).toBeFalse()

        fixture.componentRef.setInput('value', 42)
        expect(component.hasSingleChild()).toBeFalse()
    })

    it('should indicate that custom value template is available', () => {
        fixture.componentRef.setInput('customValueTemplates', { foo: {} as any, bar: {} as any })

        fixture.componentRef.setInput('key', null)
        expect(component.hasCustomValueTemplate()).toBeFalse()

        fixture.componentRef.setInput('key', 'foo')
        expect(component.hasCustomValueTemplate()).toBeTrue()

        fixture.componentRef.setInput('key', 'bar')
        expect(component.hasCustomValueTemplate()).toBeTrue()

        fixture.componentRef.setInput('key', 'baz')
        expect(component.hasCustomValueTemplate()).toBeFalse()
    })

    it('should hide the secrets', () => {
        fixture.componentRef.setInput('key', 'password')
        fixture.componentRef.setInput('value', 'foo')
        fixture.componentRef.setInput('canShowSecrets', true)
        expect(component.isSecret()).toBeTrue()

        fixture.detectChanges()

        // Extract element
        const valueElement = fixture.debugElement.query(By.css('.tree-level--leaf .tree-level__value'))
        const valueNativeElement = valueElement.nativeElement as HTMLElement
        const content = valueNativeElement.innerText
        expect(content).toBeFalsy()
    })

    it('should show the secrets after click when user can show secrets', async () => {
        fixture.componentRef.setInput('key', 'secret')
        fixture.componentRef.setInput('value', 'foo')
        fixture.componentRef.setInput('canShowSecrets', true)

        fixture.detectChanges()

        // Click on hidden value
        const valueElement = fixture.debugElement.query(By.css('.tree-level--leaf .tree-level__value'))
        let content = valueElement.nativeElement.innerText.trim()
        expect(content).toBe('')
        const summaryElement = valueElement.query(By.css('summary'))
        expect(summaryElement).not.toBeNull()
        const summaryNativeElement = summaryElement.nativeElement as HTMLElement
        summaryNativeElement.click()
        await fixture.whenRenderingDone()
        content = valueElement.nativeElement.innerText.trim()
        expect(content).toBe('foo')
    })

    it('should ignore click on the secret field when user is not a super admin', async () => {
        fixture.componentRef.setInput('key', 'secret')
        fixture.componentRef.setInput('value', 'foo')
        fixture.componentRef.setInput('canShowSecrets', false)

        fixture.detectChanges()

        const valueElement = fixture.debugElement.query(By.css('.tree-level--leaf .tree-level__value'))
        let content = valueElement.nativeElement.innerText.trim()
        expect(content).toBe('')
        const summaryElement = valueElement.query(By.css('summary'))
        expect(summaryElement).not.toBeNull()
        const summaryNativeElement = summaryElement.nativeElement as HTMLElement
        summaryNativeElement.click()
        await fixture.whenRenderingDone()
        content = valueElement.nativeElement.innerText.trim()
        expect(content).toBe('')
    })

    it('should display MAC address as an identifier in hex format by default', async () => {
        fixture.componentRef.setInput('key', 'hw-address')
        fixture.componentRef.setInput('value', '50:51:52:53:54:55')

        fixture.detectChanges()

        const valueElement = fixture.debugElement.query(By.css('.tree-level--leaf .tree-level__value'))
        const identifierElement = valueElement.query(By.directive(IdentifierComponent))
        expect(identifierElement).not.toBeNull()

        const identifierValue = valueElement.nativeElement.textContent
        expect(identifierValue).toContain('50:51:52:53:54:55')
    })

    it('should display flex ID as an identifier in text format by default', async () => {
        fixture.componentRef.setInput('key', 'flex-id')
        fixture.componentRef.setInput('value', '41:42:43:44:45:46')

        fixture.detectChanges()

        const valueElement = fixture.debugElement.query(By.css('.tree-level--leaf .tree-level__value'))
        const identifierElement = valueElement.query(By.directive(IdentifierComponent))
        expect(identifierElement).not.toBeNull()

        const identifierValue = valueElement.nativeElement.textContent
        expect(identifierValue).toContain('ABCDEF')
    })

    it('should display any ID-like value as an identifier in text format by default', async () => {
        fixture.componentRef.setInput('key', 'some-id')
        fixture.componentRef.setInput('value', '41:42:43:44:45:46')

        fixture.detectChanges()

        const valueElement = fixture.debugElement.query(By.css('.tree-level--leaf .tree-level__value'))
        const identifierElement = valueElement.query(By.directive(IdentifierComponent))
        expect(identifierElement).not.toBeNull()

        const identifierValue = valueElement.nativeElement.textContent
        expect(identifierValue).toContain('ABCDEF')
    })

    it('should display any hex value as an identifier in text format by default', async () => {
        fixture.componentRef.setInput('key', 'some-id')
        fixture.componentRef.setInput('value', '0x414243444546')

        fixture.detectChanges()

        const valueElement = fixture.debugElement.query(By.css('.tree-level--leaf .tree-level__value'))
        const identifierElement = valueElement.query(By.directive(IdentifierComponent))
        expect(identifierElement).not.toBeNull()

        const identifierValue = valueElement.nativeElement.textContent
        expect(identifierValue).toContain('ABCDEF')
    })

    it('should not display a numeric ID-like value as an identifier', async () => {
        fixture.componentRef.setInput('key', 'pool-id')
        fixture.componentRef.setInput('value', 10082)

        fixture.detectChanges()

        const valueElement = fixture.debugElement.query(By.css('.tree-level--leaf .tree-level__value'))
        expect(valueElement.query(By.directive(IdentifierComponent))).toBeNull()
        expect(valueElement.nativeElement.textContent).toContain('10082')
    })

    it('should not display a boolean ID-like value as an identifier', async () => {
        fixture.componentRef.setInput('key', 'match-client-id')
        fixture.componentRef.setInput('value', true)

        fixture.detectChanges()

        const valueElement = fixture.debugElement.query(By.css('.tree-level--leaf .tree-level__value'))
        expect(valueElement.query(By.directive(IdentifierComponent))).toBeNull()
        expect(valueElement.nativeElement.textContent).toContain('true')
    })
})

/**
 * Set of tests that requires external (not being part of component) templates
 */
describe('JsonTreeComponent-ExternalTemplates', () => {
    let component: JsonTreeComponent
    let wrapperComponent: WrapperComponent
    let fixture: ComponentFixture<WrapperComponent>

    // key/value are now plain fields on the wrapper, bound into
    // app-json-tree's inputs, rather than being written directly onto the
    // ViewChild-obtained JsonTreeComponent instance: signal inputs can only
    // be set through a real binding (or fixture.componentRef.setInput() on
    // that component's own fixture, which we don't have a direct handle to
    // here since `fixture` is the wrapper's).
    @Component({
        template: `
            <ng-template #foo>FOO</ng-template>
            <ng-template #bar>BAR</ng-template>
            <app-json-tree [key]="key" [value]="value" [customValueTemplates]="{ foo: foo, bar: bar }"></app-json-tree>
        `,
        imports: [JsonTreeComponent],
    })
    class WrapperComponent {
        @ViewChild(JsonTreeComponent, { static: true })
        innerComponentRef: JsonTreeComponent

        key: any = null
        value: any = null
    }

    beforeEach(waitForAsync(() => {
        TestBed.configureTestingModule({}).compileComponents()
    }))

    beforeEach(() => {
        fixture = TestBed.createComponent(WrapperComponent)
        wrapperComponent = fixture.componentInstance
        component = wrapperComponent.innerComponentRef
        fixture.detectChanges()
    })

    it('should create the component', () => {
        expect(component).toBeDefined()
    })

    it('should not render custom value component when assigned key is missing', async () => {
        wrapperComponent.key = 'baz'
        wrapperComponent.value = 'biz'
        await fixture.detectChanges()
        await fixture.whenRenderingDone()

        const element = fixture.debugElement.query(By.css('.tree-level__value .tree-level__value--string'))
        expect(element).not.toBeNull()
        const nativeElement = element.nativeElement as HTMLElement
        expect(nativeElement).not.toBeNull()
        const content = nativeElement.textContent
        expect(content).toBe('biz')
    })

    it('should render custom value component for assigned key and primitive value', async () => {
        wrapperComponent.key = 'foo'
        wrapperComponent.value = 'biz'
        await fixture.detectChanges()
        await fixture.whenRenderingDone()

        let element = fixture.debugElement.query(By.css('.tree-level__value'))
        expect(element).not.toBeNull()
        let nativeElement = element.nativeElement as HTMLElement
        expect(nativeElement).not.toBeNull()
        let content = nativeElement.textContent
        expect(content).toBe('FOO')

        wrapperComponent.key = 'bar'
        wrapperComponent.value = 'biz'
        await fixture.detectChanges()
        await fixture.whenRenderingDone()

        element = fixture.debugElement.query(By.css('.tree-level__value'))
        expect(element).not.toBeNull()
        nativeElement = element.nativeElement as HTMLElement
        expect(nativeElement).not.toBeNull()
        content = nativeElement.textContent
        expect(content).toBe('BAR')
    })

    it('should not render custom value component for assigned key and complex value', async () => {
        wrapperComponent.key = 'bar'
        wrapperComponent.value = { biz: 42 }
        await fixture.detectChanges()
        await fixture.whenRenderingDone()

        const element = fixture.debugElement.query(By.css('.tree-level__value.tree-level__value--object'))
        expect(element).not.toBeNull()
        const nativeElement = element.nativeElement as HTMLElement
        expect(nativeElement).not.toBeNull()
        const content = nativeElement.textContent
        expect(content).toBe('...') // Collapsed
    })

    it('should not render custom value component when element is top-level', async () => {
        wrapperComponent.key = null
        wrapperComponent.value = 'biz'
        await fixture.detectChanges()
        await fixture.whenRenderingDone()

        const element = fixture.debugElement.query(By.css('.tree-level__value .tree-level__value--string'))
        expect(element).not.toBeNull()
        const nativeElement = element.nativeElement as HTMLElement
        expect(nativeElement).not.toBeNull()
        const content = nativeElement.textContent
        expect(content).toBe('biz')
    })
})
