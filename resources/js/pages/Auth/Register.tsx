import { Form, Head, Link } from '@inertiajs/react';

import GuestLayout, { Field, SubmitButton } from '../../layouts/GuestLayout';

export default function Register() {
    return (
        <GuestLayout title="Create an account">
            <Head title="Create an account" />
            <Form action="/register" method="post" resetOnSuccess={['password']} className="space-y-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Name" name="name" autoComplete="name" error={errors.name} />
                        <Field label="Email" name="email" type="email" autoComplete="email" error={errors.email} />
                        <Field
                            label="Password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            error={errors.password}
                        />
                        <Field label="Invite code" name="invite_code" error={errors.invite_code} />
                        <SubmitButton processing={processing}>Create account</SubmitButton>
                    </>
                )}
            </Form>
            <p className="mt-4 text-sm text-muted-foreground">
                Already have an account?{' '}
                <Link href="/login" className="text-foreground underline">
                    Log in
                </Link>
            </p>
        </GuestLayout>
    );
}
