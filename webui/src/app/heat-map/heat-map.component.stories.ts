import { Meta, StoryObj, applicationConfig } from '@storybook/angular'
import { provideHttpClient, withInterceptorsFromDi } from '@angular/common/http'
import { MessageService } from '@openng/optimus-ui/api'
import { HeatMapComponent } from './heat-map.component'
import { LeaseHistogramBucket } from '../backend/model/leaseHistogramBucket'
import { toastDecorator } from '../utils-stories'

function makeBuckets(lowerBound, upperBound, bucketSize, computeFrequency): LeaseHistogramBucket[] {
    let result = []
    for (let i = 1; i <= 256; i++) {
        const frequency = computeFrequency(i)
        const frequencyPercent = frequency / bucketSize
        const bucket = {
            bucket: i,
            bucketBottom: lowerBound,
            bucketTop: upperBound,
            frequency: frequency,
            frequencyPercent: frequencyPercent,
        }
        result.push(bucket)
    }
    return result
}

export default {
    title: 'App/HeatMap',
    component: HeatMapComponent,
    decorators: [
        applicationConfig({
            providers: [MessageService, provideHttpClient(withInterceptorsFromDi())],
        }),
        toastDecorator,
    ],
    parameters: {
        mockData: [
            {
                url: 'http://localhost/api/subnets/allocationHistogram?family=4',
                method: 'GET',
                status: 200,
                delay: 1000,
                response: makeBuckets('0.0.0.0', '255.255.255.255', 16777216, (_: number) =>
                    Math.floor(Math.random() * 16777216)
                ),
            },
            {
                url: 'http://localhost/api/subnets/3/allocationHistogram',
                method: 'GET',
                status: 200,
                delay: 1000,
                response: makeBuckets('192.168.2.0', '192.168.2.255', 1, (_: number) => 0),
            },
            {
                url: 'http://localhost/api/subnets/1/allocationHistogram',
                method: 'GET',
                status: 200,
                delay: 1000,
                response: makeBuckets('172.16.0.0', '172.16.0.255', 1, (idx: number) =>
                    idx > 64 && idx <= 128 ? 1 : 0
                ),
            },
            {
                url: 'http://localhost/api/subnets/2/allocationHistogram',
                method: 'GET',
                status: 200,
                delay: 1000,
                response: makeBuckets('192.168.0.0', '192.168.255.255', 256, (idx: number) => idx),
            },
            {
                url: 'http://localhost/api/subnets/4/allocationHistogram',
                method: 'GET',
                status: 200,
                delay: 10_000,
                response: [],
            },
        ],
    },
} as Meta

type Story = StoryObj<HeatMapComponent>

export const DataLoading: Story = {
    args: {
        subnetID: 4,
    },
}

export const AllZero: Story = {
    args: {
        subnetID: 3,
    },
}

export const IncreasingFromZero: Story = {
    args: {
        subnetID: 2,
    },
}

export const SmallerThanSlash24: Story = {
    args: {
        subnetID: 1,
    },
}

export const AllOfIPv4: Story = {
    args: {
        addressFamily: 4,
    },
}
