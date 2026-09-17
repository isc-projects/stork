import { ComponentFixture, TestBed } from '@angular/core/testing'

import { ParameterViewComponent } from './parameter-view.component'

describe('ParameterViewComponent', () => {
    let component: ParameterViewComponent
    let fixture: ComponentFixture<ParameterViewComponent>

    beforeEach(async () => {
        await TestBed.compileComponents()

        fixture = TestBed.createComponent(ParameterViewComponent)
        component = fixture.componentInstance
    })

    it('should create', () => {
        expect(component).toBeTruthy()
    })

    it('should display object', () => {
        fixture.componentRef.setInput('parameter', {
            torque: 50,
            'power-output': 'regular',
            isNormal: true,
            horsePower: '',
        })
        fixture.detectChanges()

        expect(fixture.nativeElement.innerText).toContain('Torque: 50')
        expect(fixture.nativeElement.innerText).toContain('Power Output: regular')
        expect(fixture.nativeElement.innerText).toContain('Is Normal: true')
        expect(fixture.nativeElement.innerText).toContain('Horse Power: (empty)')
    })

    it('should display array', () => {
        fixture.componentRef.setInput('parameter', [50, 'regular', true, ''])
        fixture.detectChanges()

        expect(fixture.nativeElement.innerText).toContain('50')
        expect(fixture.nativeElement.innerText).toContain('regular')
        expect(fixture.nativeElement.innerText).toContain('true')
        expect(fixture.nativeElement.innerText).toContain('(empty)')
    })

    it('should display basic type value', () => {
        fixture.componentRef.setInput('parameter', 'screw')
        fixture.detectChanges()

        expect(fixture.nativeElement.innerText).toContain('screw')
    })

    it('should display placeholder for an empty object', () => {
        fixture.componentRef.setInput('parameter', {})
        fixture.detectChanges()

        expect(fixture.nativeElement.innerText).toContain('(not specified)')
    })

    it('should display placeholder for an empty array', () => {
        fixture.componentRef.setInput('parameter', [])
        fixture.detectChanges()

        expect(fixture.nativeElement.innerText).toContain('(empty)')
    })
})
