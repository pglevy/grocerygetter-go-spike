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
                        <SubmitButton processing={processing}>Log in</SubmitButton>
                    </>
                )}
            </Form>
            <p className="mt-4 text-sm text-muted-foreground">
                Have an invite code?{' '}
                <Link href="/register" className="text-foreground underline">
                    Create an account
                </Link>
            </p>
        </GuestLayout>
    );
}
