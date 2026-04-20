<?php

namespace Backlink;

final class Info
{
    public const VERSION = '0.1.0';
    public const WEBSITE = 'https://www.gpt-image-2.dev';

    public static function getInfo(): array
    {
        return [
            'name' => 'gpt_image_2_dev',
            'version' => self::VERSION,
            'website' => self::WEBSITE,
            'description' => 'Metadata package for https://www.gpt-image-2.dev.',
        ];
    }

    public static function getPlatformUrl(): string
    {
        return self::WEBSITE;
    }
}
