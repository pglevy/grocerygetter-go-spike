import { Form, Head, Link } from '@inertiajs/react';

import GuestLayout, { Field, SubmitButton } from '../../layouts/GuestLayout';

export default function Login() {
    return (
        <GuestLayout title="Log in">
            <Head title="Log in" />
            <Form action="/login" method="post" resetOnSuccess={['password']} className="space-y-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Email" name="email" type="email" autoComplete="email" error={errors.email} />
                        <Field
                            label="Password"
                            name="password"
                            type="password"
                            autoComplete="current-password"
                            error={errors.password}
                        />
                        <label className="flex items-center gap-2 text-sm">
                            <input type="checkbox" name="remember" value="true" />
                            Remember me
                        </label>
                        <SubmitButton processing={processing}>Log in</SubmitButton>
                    </>
                )}
            </Form>
            <p className="mt-4 text-sm text-gray-600">
                Have an invite code?{' '}
                <Link href="/register" className="text-gray-900 underline">
                    Create an account
                </Link>
            </p>
        </GuestLayout>
    );
}
