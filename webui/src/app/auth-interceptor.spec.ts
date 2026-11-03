import { HttpErrorResponse, HttpHandler, HttpRequest, HttpResponse } from '@angular/common/http'
import { TestBed } from '@angular/core/testing'
import { Router } from '@angular/router'
import { of, throwError } from 'rxjs'

import { AuthInterceptor } from './auth-interceptor'
import { AuthService } from './auth.service'

describe('AuthInterceptor', () => {
    let interceptor: AuthInterceptor
    let auth: jasmine.SpyObj<AuthService>
    let router: jasmine.SpyObj<Router>
    let next: jasmine.SpyObj<HttpHandler>

    const request = new HttpRequest('GET', '/api/machines')

    beforeEach(() => {
        auth = jasmine.createSpyObj('AuthService', ['destroyAuthenticatedUser'])
        router = jasmine.createSpyObj('Router', ['navigateByUrl'])
        next = jasmine.createSpyObj('HttpHandler', ['handle'])

        TestBed.configureTestingModule({
            providers: [
                AuthInterceptor,
                { provide: AuthService, useValue: auth },
                { provide: Router, useValue: router },
            ],
        })

        interceptor = TestBed.inject(AuthInterceptor)
    })

    /**
     * Runs the interceptor against a failing next handler and asserts the
     * error is rethrown.
     */
    function interceptError(err: HttpErrorResponse) {
        next.handle.and.returnValue(throwError(() => err))
        let caught: HttpErrorResponse | undefined
        interceptor.intercept(request, next).subscribe({
            next: () => fail('expected the request to fail'),
            error: (e) => {
                caught = e
            },
        })
        expect(caught).toBe(err)
    }

    it('should be created', () => {
        expect(interceptor).toBeTruthy()
    })

    it('should pass through successful responses', () => {
        const response = new HttpResponse({ status: 200, body: {} })
        next.handle.and.returnValue(of(response))

        let received: HttpResponse<unknown> | undefined
        interceptor.intercept(request, next).subscribe((event) => {
            if (event instanceof HttpResponse) {
                received = event
            }
        })

        expect(received).toBe(response)
        expect(auth.destroyAuthenticatedUser).not.toHaveBeenCalled()
        expect(router.navigateByUrl).not.toHaveBeenCalled()
    })

    it('should clear the user and redirect to login on HTTP 401', () => {
        interceptError(
            new HttpErrorResponse({
                status: 401,
                statusText: 'Unauthorized',
                error: { message: 'invalid credentials' },
            })
        )

        expect(auth.destroyAuthenticatedUser).toHaveBeenCalled()
        expect(router.navigateByUrl).toHaveBeenCalledWith('/login')
    })

    it('should clear the user and redirect to login when the session expired (403 with not-logged-in message)', () => {
        interceptError(
            new HttpErrorResponse({
                status: 403,
                statusText: 'Forbidden',
                error: { code: 403, message: 'user is not logged in' },
            })
        )

        expect(auth.destroyAuthenticatedUser).toHaveBeenCalled()
        expect(router.navigateByUrl).toHaveBeenCalledWith('/login')
    })

    it('should redirect to forbidden on HTTP 403 for unauthorized users', () => {
        interceptError(
            new HttpErrorResponse({
                status: 403,
                statusText: 'Forbidden',
                error: { code: 403, message: 'user unauthorized' },
            })
        )

        expect(auth.destroyAuthenticatedUser).not.toHaveBeenCalled()
        expect(router.navigateByUrl).toHaveBeenCalledWith('/forbidden', { skipLocationChange: true })
    })

    it('should redirect to forbidden on HTTP 403 with an unrelated message', () => {
        interceptError(
            new HttpErrorResponse({
                status: 403,
                statusText: 'Forbidden',
                error: { code: 403, message: 'machine registration disabled' },
            })
        )

        expect(auth.destroyAuthenticatedUser).not.toHaveBeenCalled()
        expect(router.navigateByUrl).toHaveBeenCalledWith('/forbidden', { skipLocationChange: true })
    })

    it('should not treat other HTTP errors as auth failures', () => {
        interceptError(
            new HttpErrorResponse({
                status: 500,
                statusText: 'Internal Server Error',
                error: { message: 'boom' },
            })
        )

        expect(auth.destroyAuthenticatedUser).not.toHaveBeenCalled()
        expect(router.navigateByUrl).not.toHaveBeenCalled()
    })
})
