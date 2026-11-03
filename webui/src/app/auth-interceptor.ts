import { HttpErrorResponse, HttpInterceptor, HttpEvent, HttpHandler, HttpRequest } from '@angular/common/http'
import { Router } from '@angular/router'
import { Injectable, inject } from '@angular/core'
import { throwError, Observable } from 'rxjs'
import { catchError } from 'rxjs/operators'

import { AuthService } from './auth.service'
import { getErrorMessage } from './utils'

@Injectable()
export class AuthInterceptor implements HttpInterceptor {
    private router = inject(Router)
    private auth = inject(AuthService)

    /**
     * It handles the authentication errors and redirects a user to login or
     * forbidden page. If the error is not authentication error, passes it through.
     */
    private handleAuthError(err: HttpErrorResponse): Observable<any> {
        // The server sometimes returns HTTP Error 403 when the session expires
        // but the browser still remembers it in the local storage. The 403 may
        // also be returned for the authorized user but not having access to the
        // particular view. Therefore, we need to look into the error message
        // field. The 'user is not logged in' indicates that the session has
        // expired.
        const message = getErrorMessage(err)
        if (err.status === 401 || message === 'user is not logged in') {
            // User is apparently no longer logged in. Remove the currently
            // authenticated user context and redirect the user to the login
            // page.
            this.auth.destroyAuthenticatedUser()
            this.router.navigateByUrl('/login')
        } else if (err.status === 403 || message === 'user unauthorized') {
            // User has no access to the given view. Let's redirect the
            // user to the error page.
            this.router.navigateByUrl('/forbidden', { skipLocationChange: true })
        }
        return throwError(() => err)
    }

    /**
     * The rxJS pipe interceptor function. It calls the authentication error
     * handler on error.
     */
    intercept(req: HttpRequest<any>, next: HttpHandler): Observable<HttpEvent<any>> {
        return next.handle(req).pipe(catchError((x) => this.handleAuthError(x)))
    }
}
