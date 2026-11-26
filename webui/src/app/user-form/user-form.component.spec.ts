import { ComponentFixture, fakeAsync, TestBed, tick } from '@angular/core/testing'
import { By } from '@angular/platform-browser'

import { UserFormComponent } from './user-form.component'
import { provideHttpClientTesting } from '@angular/common/http/testing'
import { provideHttpClient, withInterceptorsFromDi } from '@angular/common/http'
import { MessageService } from '@openng/optimus-ui/api'
import { Password } from '@openng/optimus-ui/password'
import { provideNoopAnimations } from '@angular/platform-browser/animations'
import { UserFormState } from '../forms/user-form'

describe('UserFormComponent', () => {
    let component: UserFormComponent
    let fixture: ComponentFixture<UserFormComponent>

    beforeEach(async () => {
        await TestBed.configureTestingModule({
            providers: [
                provideNoopAnimations(),
                provideHttpClientTesting(),
                provideHttpClient(withInterceptorsFromDi()),
                MessageService,
            ],
        }).compileComponents()

        fixture = TestBed.createComponent(UserFormComponent)
        component = fixture.componentInstance
        component.formState = new UserFormState()
        fixture.detectChanges()
    })

    it('should create', () => {
        expect(component).toBeTruthy()
    })

    it('should allow spaces in the password', fakeAsync(() => {
        // Initially the form should be invalid because it is empty.
        expect(component.formGroup).toBeTruthy()
        expect(component.formGroup.valid).toBeFalse()

        // Set valid data including a password containing spaces.
        component.formGroup.get('userLogin').setValue('frank')
        component.formGroup.get('userFirst').setValue('Frank')
        component.formGroup.get('userLast').setValue('Smith')
        component.formGroup.get('userGroup').setValue(1)
        component.formGroup.get('userPassword').setValue('1 password with spaces is COOL!')
        component.formGroup.get('userPassword2').setValue('1 password with spaces is COOL!')
        tick()
        fixture.detectChanges()

        // The form should be validated ok.
        expect(component.formGroup.valid).toBeTrue()
    }))

    it('should only reserve space for the password strength panel while it is shown', () => {
        const passwordDebugElement = fixture.debugElement
            .queryAll(By.directive(Password))
            .find((de) => de.attributes['inputId'] === 'userPassword')
        expect(passwordDebugElement).not.toBeNull()

        const passwordComponent = passwordDebugElement.componentInstance as Password
        const hostElement: HTMLElement = passwordDebugElement.nativeElement

        // No space is reserved until the strength panel actually opens.
        expect(hostElement.classList.contains('password-feedback-spacer')).toBeFalse()

        passwordComponent.overlayVisible = true
        fixture.detectChanges()
        expect(hostElement.classList.contains('password-feedback-spacer')).toBeTrue()

        passwordComponent.overlayVisible = false
        fixture.detectChanges()
        expect(hostElement.classList.contains('password-feedback-spacer')).toBeFalse()
    })
})
