import { Meta, StoryObj, applicationConfig } from '@storybook/angular'
import { provideHttpClient, withInterceptorsFromDi } from '@angular/common/http'
import { ConfirmationService, MessageService } from '@openng/optimus-ui/api'
import { HostTabComponent } from './host-tab.component'
import { toastDecorator } from '../utils-stories'
import { provideRouter, withHashLocation } from '@angular/router'
import { within, expect } from 'storybook/test'

/**
 * Mocked response with the leases of the host. The delay makes the lease
 * search progress visible in the stories.
 */
const leasesMock = {
    url: 'http://localhost/api/leases?hostId=1',
    method: 'GET',
    status: 200,
    delay: 2000,
    response: {
        items: [
            {
                clientId: '61:62:61:62',
                cltt: 1798789879,
                daemonId: 4,
                daemonLabel: 'DHCPv4@agent-kea',
                hostname: 'client-1.example.org',
                hwAddress: '1f:1e:1f:1e:1f:1e',
                id: 1,
                ipAddress: '192.0.2.23',
                localSubnetId: 1,
                state: 0,
                userContext: {
                    'lease-context': {
                        array: [42, 0.24, 'string', true, null],
                        nested: { bool: true, nested: { array: [1, 2, 3] }, number: 42, string: 'foobar' },
                    },
                },
                validLifetime: 3600,
            },
        ],
        conflicts: null,
        erredDaemons: null,
        total: 1,
    },
}

export default {
    title: 'App/HostTab',
    component: HostTabComponent,
    decorators: [
        applicationConfig({
            providers: [
                ConfirmationService,
                MessageService,
                provideHttpClient(withInterceptorsFromDi()),
                provideRouter(
                    [
                        { path: 'dhcp/hosts/:id', component: HostTabComponent },
                        { path: '**', component: HostTabComponent },
                    ],
                    withHashLocation()
                ),
            ],
        }),
        toastDecorator,
    ],
    parameters: {
        mockData: [leasesMock],
    },
} as Meta

type Story = StoryObj<HostTabComponent>

export const ViewDhcpv4Host: Story = {
    args: {
        host: {
            id: 1,
            hostIdentifiers: [
                {
                    idType: 'hw-address',
                    idHexValue: '51:52:53:54:55:56',
                },
            ],
            addressReservations: [
                {
                    address: '192.0.2.23',
                },
            ],
            hostname: 'mouse.example.org',
            subnetId: 1,
            subnetPrefix: '192.0.2.0/24',
            localHosts: [
                {
                    daemonId: 1,
                    daemonLabel: 'DHCPv4@localhost',
                    dataSource: 'config',
                    clientClasses: ['access-point', 'router', 'cable-modem'],
                    nextServer: '192.0.2.2',
                    serverHostname: 'myserver.example.org',
                    bootFileName: '/tmp/bootfile',
                    ipReservations: [{ address: '192.0.2.23' }],
                },
                {
                    daemonId: 2,
                    daemonLabel: 'DHCPv4@localhost',
                    dataSource: 'api',
                    clientClasses: ['access-point', 'router', 'cable-modem'],
                    nextServer: '192.0.2.2',
                    serverHostname: 'myserver.example.org',
                    bootFileName: '/tmp/bootfile',
                    ipReservations: [{ address: '192.0.2.23' }],
                },
            ],
        },
    },
}

export const ViewDhcpv6Host: Story = {
    args: {
        host: {
            id: 1,
            hostIdentifiers: [
                {
                    idType: 'duid',
                    idHexValue: '51:52:53:54',
                },
                {
                    idType: 'hw-address',
                    idHexValue: '51:52:53:54:55:56',
                },
            ],
            addressReservations: [
                {
                    address: '2001:db8:1::1',
                },
                {
                    address: '2001:db8:1::2',
                },
            ],
            prefixReservations: [
                {
                    address: '2001:db8:2::/64',
                },
                {
                    address: '2001:db8:3::/64',
                },
            ],
            hostname: 'mouse.example.org',
            subnetId: 1,
            subnetPrefix: '2001:db8:1::/64',
            localHosts: [
                {
                    daemonId: 1,
                    daemonLabel: 'DHCPv6@localhost',
                    dataSource: 'config',
                    clientClasses: ['access-point', 'router', 'cable-modem'],
                },
                {
                    daemonId: 2,
                    daemonLabel: 'DHCPv6@localhost',
                    dataSource: 'api',
                    clientClasses: ['access-point', 'router', 'cable-modem'],
                },
            ],
        },
    },
}

export const TestLeasesAreFetched: Story = {
    args: ViewDhcpv4Host.args,
    globals: {
        role: 'super-admin',
    },
    parameters: {
        // Respond quickly to keep the test short.
        mockData: [{ ...leasesMock, delay: 200 }],
    },
    play: async ({ canvasElement, userEvent }) => {
        // Arrange
        const canvas = within(canvasElement)
        const reservationsFieldset = await canvas.findByRole('group', { name: /IP Reservations/ })
        const reservations = within(reservationsFieldset)

        // Act + Assert
        await expect(reservations.queryByText(/No IP reservations configured/)).not.toBeInTheDocument()
        // We should have a "lease in use" information.
        await expect(await reservations.findByText(/in use/, {}, { timeout: 1000 })).toBeInTheDocument()
        // Lease details are hidden up front. We need to click the toggle button.
        const reservationRow = (await reservations.findByText('192.0.2.23')).closest('tr') as HTMLElement
        await expect(reservationRow).not.toBeNull()
        const button = within(reservationRow).getByRole('button')
        await userEvent.click(button)

        await expect(
            await reservations.findByText(/Found 1 assigned lease with the expiration time at/)
        ).toBeInTheDocument()
    },
}
