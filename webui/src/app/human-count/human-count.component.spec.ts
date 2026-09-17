import { ComponentFixture, TestBed } from '@angular/core/testing'

import { HumanCountComponent } from './human-count.component'

describe('HumanCountComponent', () => {
    let component: HumanCountComponent
    let fixture: ComponentFixture<HumanCountComponent>

    beforeEach(async () => {
        await TestBed.compileComponents()

        fixture = TestBed.createComponent(HumanCountComponent)
        component = fixture.componentInstance
        fixture.detectChanges()
    })

    it('should create', () => {
        expect(component).toBeTruthy()
    })

    it('should convert the string value', () => {
        fixture.componentRef.setInput('value', '42')
        expect(component.value() as any).toBe(BigInt(42))
    })

    it('should recognize a value', () => {
        fixture.componentRef.setInput('value', 42)
        expect(component.hasValue()).toBeTrue()
        fixture.componentRef.setInput('value', null)
        expect(component.hasValue()).toBeFalse()
        fixture.componentRef.setInput('value', 'foo')
        expect(component.hasValue()).toBeTrue()
    })

    it('should recognize a valid value', () => {
        fixture.componentRef.setInput('value', 42)
        expect(component.hasValidValue()).toBeTrue()
        fixture.componentRef.setInput('value', BigInt(42))
        expect(component.hasValidValue()).toBeTrue()
        fixture.componentRef.setInput('value', null)
        expect(component.hasValidValue()).toBeFalse()
        fixture.componentRef.setInput('value', 'foo')
        expect(component.hasValidValue()).toBeFalse()
    })

    it('should recognize an invalid value', () => {
        fixture.componentRef.setInput('value', 42)
        expect(component.hasInvalidValue()).toBeFalse()
        fixture.componentRef.setInput('value', BigInt(42))
        expect(component.hasInvalidValue()).toBeFalse()
        fixture.componentRef.setInput('value', null)
        expect(component.hasInvalidValue()).toBeFalse()
        fixture.componentRef.setInput('value', 'foo')
        expect(component.hasInvalidValue()).toBeTrue()
    })
})
