import { applicationConfig, Meta, StoryObj } from '@storybook/angular'
import { PasswordChangePageComponent } from './password-change-page.component'
import { provideHttpClient, withInterceptorsFromDi } from '@angular/common/http'
import { MessageService } from '@openng/optimus-ui/api'
import { AuthService } from '../auth.service'
import { MockParamMap } from '../utils'
import { of } from 'rxjs'
import { ActivatedRoute, convertToParamMap } from '@angular/router'

const meta: Meta<PasswordChangePageComponent> = {
    title: 'App/PasswordChangePage',
    component: PasswordChangePageComponent,
    decorators: [
        applicationConfig({
            providers: [
                provideHttpClient(withInterceptorsFromDi()),
                MessageService,
                {
                    provide: ActivatedRoute,
                    useValue: {
                        snapshot: { queryParamMap: new MockParamMap() },
                        queryParamMap: of(new MockParamMap()),
                        paramMap: of(convertToParamMap({ daemonId: '1' })),
                    },
                },
                {
                    provide: AuthService,
                    useValue: {
                        currentUserValue: { id: 1 },
                        isInternalUser: () => true,
                    },
                },
            ],
        }),
    ],
    parameters: {},
    args: {},
}

export default meta

type Story = StoryObj<PasswordChangePageComponent>

export const DefaultView: Story = {
    args: {},
}
